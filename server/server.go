package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lixuanqun/go-mrcp/engine"
	"github.com/lixuanqun/go-mrcp/internal/media"
	"github.com/lixuanqun/go-mrcp/internal/sdp"
	"github.com/lixuanqun/go-mrcp/internal/transport"
	"github.com/lixuanqun/go-mrcp/metrics"
	"github.com/lixuanqun/go-mrcp/mrcp"
)

// Config for MRCPv2 server core (control + resources; SIP separate).
type Config struct {
	SIPHost   string // advertised IP in SDP
	SIPAddr   string // e.g. 0.0.0.0:8060
	MRCPAddr  string // e.g. 0.0.0.0:1544 — TCP/MRCPv2
	RTPHost   string
	RTPMin    int
	RTPMax    int
	Factory   engine.Factory
	Log       *slog.Logger
}

// Server orchestrates MRCP channels, media, and resource handlers.
type Server struct {
	cfg      Config
	mrcpSrv  *transport.Server
	rtpPool  *media.Pool
	log      *slog.Logger
	factory  engine.Factory
	stats    metrics.Counters

	mu       sync.Mutex
	sessions map[string]*Session // channel-id -> session
	byCall   map[string]*Session // sip call-id -> session
}

// Session binds SIP dialog, MRCP channel, and RTP.
type Session struct {
	CallID      string
	ChannelID   string
	Resource    string
	RemoteIP    string
	RemoteRTP   int
	LocalRTP    *media.Endpoint
	MRCPConn    net.Conn
	Recognizer  engine.Recognizer
	Synthesizer engine.Synthesizer
	Format      engine.AudioFormat

	mu            sync.Mutex
	activeRecogID uint32
	speechSent    bool
	cancelRecog   context.CancelFunc
	params        map[string]string
	lastResult    engine.RecognitionResult
	grammar       []byte
	grammarType   string
}

// New creates a server.
func New(cfg Config) *Server {
	if cfg.Factory == nil {
		cfg.Factory = &engine.MockFactory{}
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.SIPHost == "" {
		cfg.SIPHost = "127.0.0.1"
	}
	if cfg.MRCPAddr == "" {
		cfg.MRCPAddr = "0.0.0.0:1544"
	}
	if cfg.RTPHost == "" {
		cfg.RTPHost = cfg.SIPHost
	}
	s := &Server{
		cfg:      cfg,
		log:      cfg.Log,
		factory:  cfg.Factory,
		sessions: make(map[string]*Session),
		byCall:   make(map[string]*Session),
		rtpPool:  &media.Pool{Host: cfg.RTPHost, Min: cfg.RTPMin, Max: cfg.RTPMax},
	}
	s.mrcpSrv = &transport.Server{
		Addr:    cfg.MRCPAddr,
		Log:     cfg.Log,
		Handler: s.handleMRCP,
	}
	return s
}

// MRCPListenAddr returns bound TCP address once started.
func (s *Server) MRCPListenAddr() string {
	return s.mrcpSrv.AddrString()
}

// StartMRCP starts TCP/MRCPv2 listener.
func (s *Server) StartMRCP(ctx context.Context) error {
	return s.mrcpSrv.ListenAndServe(ctx)
}

// MRCPPort returns the TCP listen port (must be running or Addr has port).
func (s *Server) MRCPPort() (int, error) {
	return transport.LocalPort(s.mrcpSrv.AddrString())
}

// BuildSDPAnswer creates an SDP answer for a mod_unimrcp-style offer.
func (s *Server) BuildSDPAnswer(offer *sdp.Session, callID string) (answer string, sess *Session, err error) {
	ctrl := offer.ControlMedia()
	audio := offer.AudioMedia()
	if ctrl == nil || audio == nil {
		return "", nil, fmt.Errorf("offer missing control or audio m-line")
	}
	resource := ctrl.Resource()
	if resource == "" {
		resource = mrcp.ResourceSpeechRecog
	}
	mid := audio.Attr("mid")
	if mid == "" {
		mid = "1"
	}
	cmid := ctrl.Attr("cmid")
	if cmid == "" {
		cmid = mid
	}

	ep, err := s.rtpPool.Acquire()
	if err != nil {
		return "", nil, err
	}

	channelKey := uuid.New().String()[:8]
	channelID := channelKey + "@" + resource

	remoteIP := offer.ConnAddr
	if audio.ConnAddr != "" {
		remoteIP = audio.ConnAddr
	}

	format := engine.AudioFormat{SampleRate: 8000, Channels: 1, Encoding: "pcmu"}
	pt := byte(media.PayloadPCMU)
	// Prefer PCMU if present.
	hasPCMU, hasPCMA := false, false
	for _, f := range audio.Formats {
		if f == "0" {
			hasPCMU = true
		}
		if f == "8" {
			hasPCMA = true
		}
	}
	formats := []string{"0"}
	if hasPCMU {
		formats = []string{"0"}
		if hasPCMA {
			formats = []string{"0", "8"}
		}
	} else if hasPCMA {
		formats = []string{"8"}
		format.Encoding = "pcma"
		pt = media.PayloadPCMA
	}
	ep.PayloadT = pt

	sess = &Session{
		CallID:    callID,
		ChannelID: channelID,
		Resource:  resource,
		RemoteIP:  remoteIP,
		RemoteRTP: audio.Port,
		LocalRTP:  ep,
		Format:    format,
		params:    make(map[string]string),
	}
	ep.SetRemote(remoteIP, audio.Port)
	ep.Handler = func(payloadType byte, payload []byte) {
		s.onRTP(sess, payloadType, payload)
	}
	go ep.StartRecv()

	if resource == mrcp.ResourceSpeechRecog {
		sess.Recognizer = s.factory.NewRecognizer(format)
	} else {
		sess.Synthesizer = s.factory.NewSynthesizer(format)
	}

	s.mu.Lock()
	s.sessions[channelID] = sess
	if callID != "" {
		s.byCall[callID] = sess
	}
	s.mu.Unlock()
	s.stats.IncSession()

	// Direction: for ASR client sendonly -> server recvonly; TTS opposite.
	dir := "recvonly"
	if audio.HasAttr("recvonly") || resource == mrcp.ResourceSpeechSynth {
		dir = "sendonly"
	}
	if audio.HasAttr("sendrecv") {
		dir = "sendrecv"
	}

	mrcpPort, err := s.MRCPPort()
	if err != nil {
		// parse from config addr
		mrcpPort, err = transport.LocalPort(s.cfg.MRCPAddr)
		if err != nil {
			_ = ep.Close()
			return "", nil, err
		}
	}

	ans := &sdp.Session{
		Origin:   fmt.Sprintf("go-mrcp %d %d IN IP4 %s", time.Now().Unix(), time.Now().Unix(), s.cfg.SIPHost),
		Session:  "-",
		ConnAddr: s.cfg.SIPHost,
		Timing:   "0 0",
		Media: []sdp.Media{
			{
				Type: "application", Port: mrcpPort, Proto: "TCP/MRCPv2", Formats: []string{"1"},
				Attrs: []sdp.Attr{
					{Name: "setup", Value: "passive"},
					{Name: "connection", Value: "new"},
					{Name: "channel", Value: channelID},
					{Name: "cmid", Value: cmid},
				},
			},
			{
				Type: "audio", Port: ep.Port(), Proto: "RTP/AVP", Formats: formats,
				Attrs: append(rtpmapAttrs(formats),
					sdp.Attr{Name: dir},
					sdp.Attr{Name: "mid", Value: mid},
					sdp.Attr{Name: "ptime", Value: "20"},
				),
			},
		},
	}
	return ans.Encode(), sess, nil
}

func rtpmapAttrs(formats []string) []sdp.Attr {
	var out []sdp.Attr
	for _, f := range formats {
		switch f {
		case "0":
			out = append(out, sdp.Attr{Name: "rtpmap", Value: "0 PCMU/8000"})
		case "8":
			out = append(out, sdp.Attr{Name: "rtpmap", Value: "8 PCMA/8000"})
		}
	}
	return out
}

// CloseSession releases media and channel by SIP Call-ID.
func (s *Server) CloseSession(callID string) {
	s.mu.Lock()
	sess := s.byCall[callID]
	if sess != nil {
		delete(s.byCall, callID)
		delete(s.sessions, sess.ChannelID)
	}
	s.mu.Unlock()
	if sess == nil {
		return
	}
	sess.mu.Lock()
	if sess.cancelRecog != nil {
		sess.cancelRecog()
	}
	sess.mu.Unlock()
	if sess.LocalRTP != nil {
		_ = sess.LocalRTP.Close()
	}
	s.stats.DecSession()
}

// Stats returns runtime counters.
func (s *Server) Stats() *metrics.Counters { return &s.stats }

func (s *Server) onRTP(sess *Session, pt byte, payload []byte) {
	sess.mu.Lock()
	rec := sess.Recognizer
	rid := sess.activeRecogID
	conn := sess.MRCPConn
	speechSent := sess.speechSent
	sess.mu.Unlock()
	if rec == nil || rid == 0 {
		return
	}
	_ = rec.PushAudio(payload)
	s.stats.IncRTP()
	if !speechSent {
		if sd, ok := rec.(engine.SpeechDetector); ok && sd.SpeechDetected() {
			sess.mu.Lock()
			sess.speechSent = true
			sess.mu.Unlock()
			ev := mrcp.NewEvent(mrcp.EventStartOfInput, rid, "IN-PROGRESS", sess.ChannelID)
			if conn != nil {
				_ = transport.WriteMessage(conn, ev)
			}
		}
	}
}

func (s *Server) handleMRCP(conn net.Conn, msg *mrcp.Message) []*mrcp.Message {
	metrics.MRCPMessagesIn.Add(1)
	if msg.Kind != mrcp.KindRequest {
		return nil
	}
	cid := msg.ChannelIdentifier()
	s.mu.Lock()
	sess := s.sessions[cid]
	s.mu.Unlock()
	if sess == nil {
		// Allow late bind: first message may arrive before we indexed — try suffix match.
		s.mu.Lock()
		for id, ss := range s.sessions {
			if id == cid {
				sess = ss
				break
			}
		}
		s.mu.Unlock()
	}
	if sess == nil {
		s.log.Warn("unknown channel", "channel", cid)
		return []*mrcp.Message{mrcp.NewResponse(405, "COMPLETE", msg.RequestID, cid)}
	}
	sess.mu.Lock()
	sess.MRCPConn = conn
	sess.mu.Unlock()

	switch msg.Method {
	case mrcp.MethodSetParams:
		return s.onSetParams(sess, msg)
	case mrcp.MethodGetParams:
		return s.onGetParams(sess, msg)
	case mrcp.MethodDefineGrammar:
		return s.onDefineGrammar(sess, msg)
	case mrcp.MethodRecognize:
		return s.onRecognize(sess, conn, msg)
	case mrcp.MethodStop:
		return s.onStop(sess, msg)
	case mrcp.MethodGetResult:
		return s.onGetResult(sess, msg)
	case mrcp.MethodSpeak:
		return s.onSpeak(sess, conn, msg)
	case mrcp.MethodStartInputTimers:
		return []*mrcp.Message{mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)}
	default:
		return []*mrcp.Message{mrcp.NewResponse(405, "COMPLETE", msg.RequestID, sess.ChannelID)}
	}
}

func (s *Server) onSetParams(sess *Session, msg *mrcp.Message) []*mrcp.Message {
	sess.mu.Lock()
	for k, v := range msg.Headers {
		if k == "Channel-Identifier" || k == "Content-Length" {
			continue
		}
		sess.params[k] = v
	}
	sess.mu.Unlock()
	return []*mrcp.Message{mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)}
}

func (s *Server) onGetParams(sess *Session, msg *mrcp.Message) []*mrcp.Message {
	resp := mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)
	sess.mu.Lock()
	for k, v := range sess.params {
		resp.SetHeader(k, v)
	}
	sess.mu.Unlock()
	return []*mrcp.Message{resp}
}

func (s *Server) onDefineGrammar(sess *Session, msg *mrcp.Message) []*mrcp.Message {
	sess.mu.Lock()
	sess.grammar = append([]byte(nil), msg.Body...)
	sess.grammarType = msg.Header("Content-Type")
	sess.mu.Unlock()
	return []*mrcp.Message{mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)}
}

func (s *Server) onRecognize(sess *Session, conn net.Conn, msg *mrcp.Message) []*mrcp.Message {
	if sess.Recognizer == nil {
		sess.Recognizer = s.factory.NewRecognizer(sess.Format)
	}
	grammar := msg.Body
	ctype := msg.Header("Content-Type")
	sess.mu.Lock()
	if len(grammar) == 0 {
		grammar = sess.grammar
		ctype = sess.grammarType
	}
	if sess.cancelRecog != nil {
		sess.cancelRecog()
	}
	ctx, cancel := context.WithCancel(context.Background())
	sess.cancelRecog = cancel
	sess.activeRecogID = msg.RequestID
	sess.speechSent = false
	sess.mu.Unlock()

	_ = sess.Recognizer.Start(ctx, grammar, ctype)
	s.stats.IncRecognize()

	go func() {
		res, err := sess.Recognizer.Result(ctx)
		if err != nil {
			return
		}
		sess.mu.Lock()
		sess.lastResult = res
		sess.activeRecogID = 0
		sess.mu.Unlock()
		ev := mrcp.NewEvent(mrcp.EventRecognitionComplete, msg.RequestID, "COMPLETE", sess.ChannelID)
		ev.SetHeader("Completion-Cause", res.CompletionCause)
		if len(res.Body) > 0 {
			ev.SetHeader("Content-Type", res.ContentType)
			ev.Body = res.Body
		}
		_ = transport.WriteMessage(conn, ev)
	}()

	return []*mrcp.Message{mrcp.NewResponse(200, "IN-PROGRESS", msg.RequestID, sess.ChannelID)}
}

func (s *Server) onStop(sess *Session, msg *mrcp.Message) []*mrcp.Message {
	sess.mu.Lock()
	if sess.cancelRecog != nil {
		sess.cancelRecog()
	}
	rid := sess.activeRecogID
	sess.activeRecogID = 0
	sess.mu.Unlock()
	if sess.Recognizer != nil {
		_ = sess.Recognizer.Stop()
	}
	if sess.Synthesizer != nil {
		_ = sess.Synthesizer.Stop()
	}
	_ = rid
	return []*mrcp.Message{mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)}
}

func (s *Server) onGetResult(sess *Session, msg *mrcp.Message) []*mrcp.Message {
	resp := mrcp.NewResponse(200, "COMPLETE", msg.RequestID, sess.ChannelID)
	sess.mu.Lock()
	res := sess.lastResult
	sess.mu.Unlock()
	if len(res.Body) > 0 {
		resp.SetHeader("Content-Type", res.ContentType)
		resp.Body = res.Body
	}
	return []*mrcp.Message{resp}
}

func (s *Server) onSpeak(sess *Session, conn net.Conn, msg *mrcp.Message) []*mrcp.Message {
	if sess.Synthesizer == nil {
		sess.Synthesizer = s.factory.NewSynthesizer(sess.Format)
	}
	_ = sess.Synthesizer.Speak(context.Background(), msg.Body, msg.Header("Content-Type"))
	s.stats.IncSpeak()
	go func() {
		buf := make([]byte, 160) // 20ms @ 8k PCMU
		first := true
		for {
			n, err := sess.Synthesizer.ReadAudio(buf)
			if n > 0 && sess.LocalRTP != nil {
				_ = sess.LocalRTP.Send(buf[:n], first)
				first = false
				time.Sleep(20 * time.Millisecond)
			}
			if err != nil {
				break
			}
		}
		ev := mrcp.NewEvent(mrcp.EventSpeakComplete, msg.RequestID, "COMPLETE", sess.ChannelID)
		ev.SetHeader("Completion-Cause", "000 normal")
		_ = transport.WriteMessage(conn, ev)
	}()
	return []*mrcp.Message{mrcp.NewResponse(200, "IN-PROGRESS", msg.RequestID, sess.ChannelID)}
}
