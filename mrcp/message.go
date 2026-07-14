// Package mrcp provides MRCPv2 message types and codecs (RFC 6787).
package mrcp

import (
	"fmt"
	"io"
	"strings"
)

const Version = "MRCP/2.0"

// Message kinds.
const (
	KindRequest  = "request"
	KindResponse = "response"
	KindEvent    = "event"
)

// Common methods / events.
const (
	MethodSetParams        = "SET-PARAMS"
	MethodGetParams        = "GET-PARAMS"
	MethodDefineGrammar    = "DEFINE-GRAMMAR"
	MethodRecognize        = "RECOGNIZE"
	MethodInterpret        = "INTERPRET"
	MethodGetResult        = "GET-RESULT"
	MethodStop             = "STOP"
	MethodStartInputTimers = "START-INPUT-TIMERS"
	MethodSpeak            = "SPEAK"
	MethodPause            = "PAUSE"
	MethodResume           = "RESUME"
	MethodBargainIn        = "BARGE-IN-OCCURRED"

	EventStartOfInput             = "START-OF-INPUT"
	EventRecognitionComplete      = "RECOGNITION-COMPLETE"
	EventSpeakComplete            = "SPEAK-COMPLETE"
	EventInterpretationComplete   = "INTERPRETATION-COMPLETE"
)

// Resource types in Channel-Identifier.
const (
	ResourceSpeechRecog = "speechrecog"
	ResourceSpeechSynth = "speechsynth"
)

// Completion causes (subset).
const (
	CompletionSuccess            = "000 success"
	CompletionNoMatch            = "001 no-match"
	CompletionNoInputTimeout     = "002 no-input-timeout"
	CompletionRecognitionTimeout = "003 recognition-timeout"
	CompletionTooMuchSpeech      = "005 too-much-speech-timeout"
	CompletionURIFailure         = "007 uri-failure"
	CompletionError              = "008 error"
	CompletionMaxtime            = "010 maxtime-speech-timeout"
)

// Message is a complete MRCPv2 message.
type Message struct {
	Kind         string // request | response | event
	Method       string // method or event name
	RequestID    uint32
	Status       int    // response status code; 0 if N/A
	RequestState string // COMPLETE | IN-PROGRESS | PENDING
	Headers      map[string]string
	Body         []byte
}

// NewMessage creates an empty message with headers map.
func NewMessage() *Message {
	return &Message{Headers: make(map[string]string)}
}

// ChannelIdentifier returns Channel-Identifier header.
func (m *Message) ChannelIdentifier() string {
	return m.Header("Channel-Identifier")
}

// SetChannelIdentifier sets Channel-Identifier.
func (m *Message) SetChannelIdentifier(id string) {
	m.SetHeader("Channel-Identifier", id)
}

// Header returns a header value (case-insensitive name).
func (m *Message) Header(name string) string {
	if m.Headers == nil {
		return ""
	}
	if v, ok := m.Headers[name]; ok {
		return v
	}
	lower := strings.ToLower(name)
	for k, v := range m.Headers {
		if strings.ToLower(k) == lower {
			return v
		}
	}
	return ""
}

// SetHeader sets a header preserving the given casing.
func (m *Message) SetHeader(name, value string) {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	lower := strings.ToLower(name)
	for k := range m.Headers {
		if strings.ToLower(k) == lower {
			delete(m.Headers, k)
			break
		}
	}
	m.Headers[name] = value
}

// ContentLength returns body length.
func (m *Message) ContentLength() int {
	return len(m.Body)
}

// WriteTo encodes and writes to w.
func (m *Message) WriteTo(w io.Writer) (int64, error) {
	b, err := m.Encode()
	if err != nil {
		return 0, err
	}
	n, err := w.Write(b)
	return int64(n), err
}

// ParseChannelIdentifier splits "id@resource".
func ParseChannelIdentifier(s string) (id, resource string, err error) {
	parts := strings.SplitN(s, "@", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid Channel-Identifier %q", s)
	}
	return parts[0], parts[1], nil
}

// NewRequest builds a request message.
func NewRequest(method string, requestID uint32, channelID string) *Message {
	m := NewMessage()
	m.Kind = KindRequest
	m.Method = method
	m.RequestID = requestID
	m.SetChannelIdentifier(channelID)
	return m
}

// NewResponse builds a response.
func NewResponse(status int, state string, requestID uint32, channelID string) *Message {
	m := NewMessage()
	m.Kind = KindResponse
	m.Status = status
	m.RequestState = state
	m.RequestID = requestID
	m.SetChannelIdentifier(channelID)
	return m
}

// NewEvent builds an event.
func NewEvent(name string, requestID uint32, state, channelID string) *Message {
	m := NewMessage()
	m.Kind = KindEvent
	m.Method = name
	m.RequestID = requestID
	m.RequestState = state
	m.SetChannelIdentifier(channelID)
	return m
}
