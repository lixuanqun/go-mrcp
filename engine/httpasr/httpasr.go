// Package httpasr is a stub adapter for remote ASR over HTTP JSON.
package httpasr

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/lixuanqun/go-mrcp/engine"
	"github.com/lixuanqun/go-mrcp/mrcp"
)

// Config for HTTP ASR.
type Config struct {
	URL     string
	Timeout time.Duration
	Client  *http.Client
}

// Factory implements engine.Factory with HTTP ASR and mock TTS.
type Factory struct {
	ASR Config
	TTS engine.Factory
}

func (f *Factory) NewRecognizer(format engine.AudioFormat) engine.Recognizer {
	return &recognizer{cfg: f.ASR, format: format}
}

func (f *Factory) NewSynthesizer(format engine.AudioFormat) engine.Synthesizer {
	base := f.TTS
	if base == nil {
		base = &engine.MockFactory{}
	}
	return base.NewSynthesizer(format)
}

type recognizer struct {
	cfg    Config
	format engine.AudioFormat
	mu     sync.Mutex
	buf    bytes.Buffer
	done   chan struct{}
	once   sync.Once
	result engine.RecognitionResult
	err    error
}

func (r *recognizer) Start(ctx context.Context, grammar []byte, contentType string) error {
	r.mu.Lock()
	r.done = make(chan struct{})
	r.mu.Unlock()
	go func() {
		select {
		case <-ctx.Done():
			r.finish(context.Background())
		case <-time.After(5 * time.Second):
			r.finish(ctx)
		}
	}()
	return nil
}

func (r *recognizer) PushAudio(frame []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err := r.buf.Write(frame)
	return err
}

func (r *recognizer) Stop() error {
	r.finish(context.Background())
	return nil
}

func (r *recognizer) Result(ctx context.Context) (engine.RecognitionResult, error) {
	r.mu.Lock()
	ch := r.done
	r.mu.Unlock()
	if ch == nil {
		return engine.RecognitionResult{}, fmt.Errorf("not started")
	}
	select {
	case <-ctx.Done():
		r.finish(context.Background())
		<-ch
	case <-ch:
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.result, r.err
}

func (r *recognizer) finish(ctx context.Context) {
	r.once.Do(func() {
		defer close(r.done)
		r.mu.Lock()
		audio := append([]byte(nil), r.buf.Bytes()...)
		r.mu.Unlock()
		res, err := r.callHTTP(ctx, audio)
		r.mu.Lock()
		r.result, r.err = res, err
		r.mu.Unlock()
	})
}

func (r *recognizer) callHTTP(ctx context.Context, audio []byte) (engine.RecognitionResult, error) {
	if r.cfg.URL == "" {
		return engine.RecognitionResult{
			Text:            "http-asr-unconfigured",
			Confidence:      0.5,
			CompletionCause: mrcp.CompletionSuccess,
			Body:            []byte(`<?xml version="1.0"?><result><interpretation><input>http-asr-unconfigured</input></interpretation></result>`),
			ContentType:     "application/nlsml+xml",
		}, nil
	}
	client := r.cfg.Client
	if client == nil {
		client = http.DefaultClient
	}
	timeout := r.cfg.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	payload, _ := json.Marshal(map[string]any{
		"encoding":    r.format.Encoding,
		"sample_rate": r.format.SampleRate,
		"audio_b64":   base64.StdEncoding.EncodeToString(audio),
	})
	req, err := http.NewRequestWithContext(cctx, http.MethodPost, r.cfg.URL, bytes.NewReader(payload))
	if err != nil {
		return engine.RecognitionResult{CompletionCause: mrcp.CompletionError}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return engine.RecognitionResult{CompletionCause: mrcp.CompletionError}, err
	}
	defer resp.Body.Close()
	var out struct {
		Text       string  `json:"text"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return engine.RecognitionResult{CompletionCause: mrcp.CompletionError}, err
	}
	if out.Text == "" {
		return engine.RecognitionResult{CompletionCause: mrcp.CompletionNoMatch}, fmt.Errorf("empty asr text")
	}
	body := []byte(fmt.Sprintf(`<?xml version="1.0"?><result><interpretation confidence="%.2f"><input mode="speech">%s</input></interpretation></result>`, out.Confidence, out.Text))
	return engine.RecognitionResult{
		Text:            out.Text,
		Confidence:      out.Confidence,
		CompletionCause: mrcp.CompletionSuccess,
		Body:            body,
		ContentType:     "application/nlsml+xml",
	}, nil
}
