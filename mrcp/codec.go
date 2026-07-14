package mrcp

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Decode parses one MRCPv2 message from data (must be complete).
func Decode(data []byte) (*Message, error) {
	return Read(bytes.NewReader(data))
}

// Read reads one framed MRCPv2 message from r.
func Read(r io.Reader) (*Message, error) {
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReader(r)
	}

	line, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return nil, fmt.Errorf("invalid start line: %q", line)
	}
	if fields[0] != Version {
		return nil, fmt.Errorf("unsupported version %q", fields[0])
	}
	msgLen, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, fmt.Errorf("bad message-length: %w", err)
	}

	m := NewMessage()
	// Determine kind by shape of remaining tokens.
	// request: METHOD request-id
	// response: status-code request-state request-id
	// event: event-name request-id request-state
	rest := fields[2:]
	if status, err := strconv.Atoi(rest[0]); err == nil && len(rest) >= 3 {
		m.Kind = KindResponse
		m.Status = status
		m.RequestState = rest[1]
		rid, err := strconv.ParseUint(rest[2], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("bad request-id: %w", err)
		}
		m.RequestID = uint32(rid)
	} else if len(rest) >= 3 && (rest[2] == "COMPLETE" || rest[2] == "IN-PROGRESS" || rest[2] == "PENDING") {
		m.Kind = KindEvent
		m.Method = rest[0]
		rid, err := strconv.ParseUint(rest[1], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("bad request-id: %w", err)
		}
		m.RequestID = uint32(rid)
		m.RequestState = rest[2]
	} else if len(rest) >= 2 {
		m.Kind = KindRequest
		m.Method = rest[0]
		rid, err := strconv.ParseUint(rest[1], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("bad request-id: %w", err)
		}
		m.RequestID = uint32(rid)
	} else {
		return nil, fmt.Errorf("cannot classify start line: %q", line)
	}

	// Headers until empty line.
	for {
		hline, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		hline = strings.TrimRight(hline, "\r\n")
		if hline == "" {
			break
		}
		colon := strings.IndexByte(hline, ':')
		if colon < 0 {
			return nil, fmt.Errorf("bad header: %q", hline)
		}
		name := strings.TrimSpace(hline[:colon])
		value := strings.TrimSpace(hline[colon+1:])
		m.SetHeader(name, value)
	}

	cl := 0
	if v := m.Header("Content-Length"); v != "" {
		cl, err = strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("bad Content-Length: %w", err)
		}
	}
	if cl > 0 {
		m.Body = make([]byte, cl)
		if _, err := io.ReadFull(br, m.Body); err != nil {
			return nil, err
		}
	}

	_ = msgLen // validated loosely; framing relies on Content-Length for body
	return m, nil
}

// Encode writes wire bytes. message-length equals total octet size.
func (m *Message) Encode() ([]byte, error) {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}

	var hdr bytes.Buffer
	written := map[string]bool{}
	writeHdr := func(k, v string) {
		fmt.Fprintf(&hdr, "%s: %s\r\n", k, v)
		written[strings.ToLower(k)] = true
	}
	if cid := m.Header("Channel-Identifier"); cid != "" {
		writeHdr("Channel-Identifier", cid)
	}
	for k, v := range m.Headers {
		lk := strings.ToLower(k)
		if lk == "channel-identifier" || lk == "content-length" {
			continue
		}
		writeHdr(k, v)
	}
	writeHdr("Content-Length", strconv.Itoa(len(m.Body)))
	hdr.WriteString("\r\n")

	build := func(msgLen int) []byte {
		var start string
		switch m.Kind {
		case KindRequest:
			start = fmt.Sprintf("%s %d %s %d", Version, msgLen, m.Method, m.RequestID)
		case KindResponse:
			start = fmt.Sprintf("%s %d %d %s %d", Version, msgLen, m.Status, m.RequestState, m.RequestID)
		case KindEvent:
			start = fmt.Sprintf("%s %d %s %d %s", Version, msgLen, m.Method, m.RequestID, m.RequestState)
		default:
			return nil
		}
		var out bytes.Buffer
		out.WriteString(start)
		out.WriteString("\r\n")
		out.Write(hdr.Bytes())
		out.Write(m.Body)
		return out.Bytes()
	}

	if m.Kind != KindRequest && m.Kind != KindResponse && m.Kind != KindEvent {
		return nil, fmt.Errorf("unknown message kind %q", m.Kind)
	}

	n := 0
	var out []byte
	for i := 0; i < 5; i++ {
		out = build(n)
		if out == nil {
			return nil, fmt.Errorf("unknown message kind %q", m.Kind)
		}
		if len(out) == n {
			return out, nil
		}
		n = len(out)
	}
	return out, nil
}
