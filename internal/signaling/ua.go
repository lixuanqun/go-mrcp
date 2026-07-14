// Package signaling implements a minimal SIP UAS for MRCPv2 (INVITE/ACK/BYE/OPTIONS).
// Intentionally small so go-mrcp builds on Go 1.21+ without sipgo.
package signaling

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lixuanqun/go-mrcp/internal/sdp"
	"github.com/lixuanqun/go-mrcp/server"
)

// UAConfig configures the SIP user agent server.
type UAConfig struct {
	ListenAddr string
	PublicHost string
	Log        *slog.Logger
	MRCP       *server.Server
}

// UA is a SIP UAS accepting INVITE from mod_unimrcp.
type UA struct {
	cfg  UAConfig
	log  *slog.Logger
	mrcp *server.Server

	udp *net.UDPConn
	tcp net.Listener

	mu    sync.Mutex
	tags  map[string]string // call-id -> local to-tag
}

// NewUA creates the SIP stack (not yet listening).
func NewUA(cfg UAConfig) (*UA, error) {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.MRCP == nil {
		return nil, fmt.Errorf("MRCP server required")
	}
	if cfg.PublicHost == "" {
		cfg.PublicHost = "127.0.0.1"
	}
	return &UA{
		cfg:  cfg,
		log:  cfg.Log,
		mrcp: cfg.MRCP,
		tags: make(map[string]string),
	}, nil
}

// ListenAndServe starts UDP+TCP SIP listeners.
func (u *UA) ListenAndServe(ctx context.Context) error {
	udpAddr, err := net.ResolveUDPAddr("udp", u.cfg.ListenAddr)
	if err != nil {
		return err
	}
	udp, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return err
	}
	u.udp = udp

	tcp, err := net.Listen("tcp", u.cfg.ListenAddr)
	if err != nil {
		_ = udp.Close()
		return err
	}
	u.tcp = tcp

	go u.serveUDP(ctx)
	go u.serveTCP(ctx)

	<-ctx.Done()
	_ = udp.Close()
	_ = tcp.Close()
	return nil
}

// Close shuts down listeners.
func (u *UA) Close() error {
	if u.udp != nil {
		_ = u.udp.Close()
	}
	if u.tcp != nil {
		_ = u.tcp.Close()
	}
	return nil
}

func (u *UA) serveUDP(ctx context.Context) {
	buf := make([]byte, 65535)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		_ = u.udp.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, addr, err := u.udp.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return
		}
		resp := u.handle(buf[:n])
		if len(resp) > 0 {
			_, _ = u.udp.WriteToUDP(resp, addr)
		}
	}
}

func (u *UA) serveTCP(ctx context.Context) {
	for {
		c, err := u.tcp.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				return
			}
		}
		go func(conn net.Conn) {
			defer conn.Close()
			buf := make([]byte, 65535)
			_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			resp := u.handle(buf[:n])
			if len(resp) > 0 {
				_, _ = conn.Write(resp)
			}
		}(c)
	}
}

func (u *UA) handle(raw []byte) []byte {
	msg, err := parseSIP(raw)
	if err != nil {
		u.log.Debug("sip parse error", "err", err)
		return nil
	}
	switch strings.ToUpper(msg.Method) {
	case "INVITE":
		return u.onInvite(msg)
	case "ACK":
		return nil
	case "BYE":
		return u.onBye(msg)
	case "OPTIONS":
		return buildResponse(msg, 200, "OK", nil, u.contact(), "")
	default:
		return buildResponse(msg, 405, "Method Not Allowed", nil, u.contact(), "")
	}
}

func (u *UA) contact() string {
	port := portFromAddr(u.cfg.ListenAddr)
	return fmt.Sprintf("<sip:go-mrcp@%s:%d>", u.cfg.PublicHost, port)
}

func (u *UA) onInvite(req *sipMsg) []byte {
	offer, err := sdp.Parse(string(req.Body))
	if err != nil {
		u.log.Error("sdp parse failed", "err", err)
		return buildResponse(req, 400, "Bad SDP", nil, u.contact(), "")
	}
	answer, sess, err := u.mrcp.BuildSDPAnswer(offer, req.Header("Call-ID"))
	if err != nil {
		u.log.Error("sdp answer failed", "err", err)
		return buildResponse(req, 500, "Server Error", nil, u.contact(), "")
	}
	tag := uuid.New().String()[:8]
	u.mu.Lock()
	u.tags[req.Header("Call-ID")] = tag
	u.mu.Unlock()
	u.log.Info("session allocated", "call-id", req.Header("Call-ID"), "channel", sess.ChannelID, "rtp", sess.LocalRTP.Port())
	return buildResponse(req, 200, "OK", []byte(answer), u.contact(), tag)
}

func (u *UA) onBye(req *sipMsg) []byte {
	callID := req.Header("Call-ID")
	u.mrcp.CloseSession(callID)
	u.mu.Lock()
	delete(u.tags, callID)
	u.mu.Unlock()
	u.log.Info("session closed", "call-id", callID)
	return buildResponse(req, 200, "OK", nil, u.contact(), "")
}

type sipMsg struct {
	Method  string
	RequestURI string
	Headers map[string]string
	Body    []byte
	RawVia  []string
}

func parseSIP(raw []byte) (*sipMsg, error) {
	parts := bytes.SplitN(raw, []byte("\r\n\r\n"), 2)
	lines := strings.Split(string(parts[0]), "\r\n")
	if len(lines) < 1 {
		return nil, fmt.Errorf("empty")
	}
	start := strings.Fields(lines[0])
	if len(start) < 3 {
		return nil, fmt.Errorf("bad start line")
	}
	m := &sipMsg{
		Method:     start[0],
		RequestURI: start[1],
		Headers:    make(map[string]string),
	}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		i := strings.IndexByte(line, ':')
		if i < 0 {
			continue
		}
		name := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		if strings.EqualFold(name, "Via") {
			m.RawVia = append(m.RawVia, val)
			continue
		}
		m.Headers[name] = val
	}
	if len(parts) > 1 {
		m.Body = parts[1]
		// trim if Content-Length shorter
		if cl := m.Header("Content-Length"); cl != "" {
			n, _ := strconv.Atoi(cl)
			if n >= 0 && n < len(m.Body) {
				m.Body = m.Body[:n]
			}
		}
	}
	return m, nil
}

func (m *sipMsg) Header(name string) string {
	if v, ok := m.Headers[name]; ok {
		return v
	}
	for k, v := range m.Headers {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

func buildResponse(req *sipMsg, code int, reason string, body []byte, contact, toTag string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "SIP/2.0 %d %s\r\n", code, reason)
	for _, via := range req.RawVia {
		fmt.Fprintf(&b, "Via: %s\r\n", via)
	}
	fmt.Fprintf(&b, "From: %s\r\n", req.Header("From"))
	to := req.Header("To")
	if toTag != "" && !strings.Contains(strings.ToLower(to), "tag=") {
		to = to + ";tag=" + toTag
	}
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Call-ID: %s\r\n", req.Header("Call-ID"))
	cseq := req.Header("CSeq")
	fmt.Fprintf(&b, "CSeq: %s\r\n", cseq)
	fmt.Fprintf(&b, "Contact: %s\r\n", contact)
	fmt.Fprintf(&b, "User-Agent: go-mrcp\r\n")
	if len(body) > 0 {
		fmt.Fprintf(&b, "Content-Type: application/sdp\r\n")
		fmt.Fprintf(&b, "Content-Length: %d\r\n\r\n", len(body))
		b.Write(body)
	} else {
		b.WriteString("Content-Length: 0\r\n\r\n")
	}
	return []byte(b.String())
}

func portFromAddr(addr string) int {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 8060
	}
	p, _ := strconv.Atoi(port)
	if p == 0 {
		return 8060
	}
	return p
}

// WaitReady sleeps briefly so listeners bind (tests).
func WaitReady() { time.Sleep(100 * time.Millisecond) }
