package metrics

import (
	"expvar"
	"sync/atomic"
)

var (
	SessionsOpened  = expvar.NewInt("gomrcp_sessions_opened")
	SessionsClosed  = expvar.NewInt("gomrcp_sessions_closed")
	RecognizeCount  = expvar.NewInt("gomrcp_recognize_count")
	SpeakCount      = expvar.NewInt("gomrcp_speak_count")
	RTPPacketsRecv  = expvar.NewInt("gomrcp_rtp_packets_recv")
	MRCPMessagesIn  = expvar.NewInt("gomrcp_mrcp_messages_in")
)

// Counters is a lightweight atomic snapshot for embedding without expvar.
type Counters struct {
	Sessions atomic.Int64
	Recognize atomic.Int64
	Speak     atomic.Int64
	RTPRecv   atomic.Int64
}

func (c *Counters) IncSession()   { c.Sessions.Add(1); SessionsOpened.Add(1) }
func (c *Counters) DecSession()   { SessionsClosed.Add(1) }
func (c *Counters) IncRecognize() { c.Recognize.Add(1); RecognizeCount.Add(1) }
func (c *Counters) IncSpeak()     { c.Speak.Add(1); SpeakCount.Add(1) }
func (c *Counters) IncRTP()       { c.RTPRecv.Add(1); RTPPacketsRecv.Add(1) }
