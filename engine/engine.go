// Package engine defines pluggable ASR/TTS backends for go-mrcp.
package engine

import (
	"context"
	"io"
	"sync"
	"time"
)

// AudioFormat describes PCM samples delivered to engines.
type AudioFormat struct {
	SampleRate int // e.g. 8000
	Channels   int // 1
	// Encoding of PushAudio payloads: "pcmu", "pcma", or "pcm16"
	Encoding string
}

// RecognitionResult is returned when ASR completes.
type RecognitionResult struct {
	Text            string
	Confidence      float64
	CompletionCause string // mrcp cause string, e.g. "000 success"
	Body            []byte // optional NLSML / application body
	ContentType     string
}

// Recognizer is an ASR engine instance bound to one MRCP channel/session.
type Recognizer interface {
	Start(ctx context.Context, grammar []byte, contentType string) error
	PushAudio(frame []byte) error
	Stop() error
	// Result blocks until complete or ctx done.
	Result(ctx context.Context) (RecognitionResult, error)
}

// Synthesizer is a TTS engine instance.
type Synthesizer interface {
	Speak(ctx context.Context, text []byte, contentType string) error
	// ReadAudio returns encoded frames (PCMU/PCMA) until EOF/error.
	ReadAudio(buf []byte) (int, error)
	Stop() error
}

// Factory creates per-session engines.
type Factory interface {
	NewRecognizer(format AudioFormat) Recognizer
	NewSynthesizer(format AudioFormat) Synthesizer
}

// MockFactory returns deterministic mock engines.
type MockFactory struct {
	ASRText       string
	ASRDelay      time.Duration
	TTSPayload    []byte // raw PCMU frames concatenated
	DetectSpeechAfter time.Duration
}

func (f *MockFactory) NewRecognizer(format AudioFormat) Recognizer {
	delay := f.ASRDelay
	if delay == 0 {
		delay = 200 * time.Millisecond
	}
	speechAfter := f.DetectSpeechAfter
	if speechAfter == 0 {
		speechAfter = 50 * time.Millisecond
	}
	text := f.ASRText
	if text == "" {
		text = "yes"
	}
	return &mockRecognizer{
		format:      format,
		text:        text,
		delay:       delay,
		speechAfter: speechAfter,
		done:        make(chan struct{}),
	}
}

func (f *MockFactory) NewSynthesizer(format AudioFormat) Synthesizer {
	payload := f.TTSPayload
	if len(payload) == 0 {
		// ~200ms of silence PCMU (0xFF)
		payload = make([]byte, 1600)
		for i := range payload {
			payload[i] = 0xFF
		}
	}
	return &mockSynthesizer{format: format, data: payload}
}

type mockRecognizer struct {
	format      AudioFormat
	text        string
	delay       time.Duration
	speechAfter time.Duration
	mu          sync.Mutex
	started     time.Time
	bytes       int
	stopped     bool
	done        chan struct{}
	once        sync.Once
}

func (m *mockRecognizer) Start(ctx context.Context, grammar []byte, contentType string) error {
	m.mu.Lock()
	m.started = time.Now()
	m.mu.Unlock()
	go func() {
		select {
		case <-ctx.Done():
			m.finish()
		case <-time.After(m.delay):
			m.finish()
		}
	}()
	return nil
}

func (m *mockRecognizer) finish() {
	m.once.Do(func() { close(m.done) })
}

func (m *mockRecognizer) PushAudio(frame []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bytes += len(frame)
	return nil
}

func (m *mockRecognizer) Stop() error {
	m.mu.Lock()
	m.stopped = true
	m.mu.Unlock()
	m.finish()
	return nil
}

func (m *mockRecognizer) Result(ctx context.Context) (RecognitionResult, error) {
	select {
	case <-ctx.Done():
		return RecognitionResult{}, ctx.Err()
	case <-m.done:
	}
	m.mu.Lock()
	stopped := m.stopped
	m.mu.Unlock()
	cause := "000 success"
	if stopped {
		cause = "000 success"
	}
	nlsml := []byte(`<?xml version="1.0"?><result><interpretation confidence="0.9"><input mode="speech">` + m.text + `</input></interpretation></result>`)
	return RecognitionResult{
		Text:            m.text,
		Confidence:      0.9,
		CompletionCause: cause,
		Body:            nlsml,
		ContentType:     "application/nlsml+xml",
	}, nil
}

// SpeechDetected reports whether enough time/audio passed (for START-OF-INPUT).
func (m *mockRecognizer) SpeechDetected() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started.IsZero() {
		return false
	}
	return time.Since(m.started) >= m.speechAfter || m.bytes > 320
}

type mockSynthesizer struct {
	format AudioFormat
	data   []byte
	off    int
	mu     sync.Mutex
}

func (m *mockSynthesizer) Speak(ctx context.Context, text []byte, contentType string) error {
	return nil
}

func (m *mockSynthesizer) ReadAudio(buf []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.off >= len(m.data) {
		return 0, io.EOF
	}
	n := copy(buf, m.data[m.off:])
	m.off += n
	return n, nil
}

func (m *mockSynthesizer) Stop() error {
	m.mu.Lock()
	m.off = len(m.data)
	m.mu.Unlock()
	return nil
}

// AsSpeechDetector optional interface for START-OF-INPUT.
type SpeechDetector interface {
	SpeechDetected() bool
}
