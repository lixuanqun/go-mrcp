// Package sdp provides a minimal SDP parser/builder for MRCPv2 sessions.
package sdp

import (
	"fmt"
	"strconv"
	"strings"
)

// Session is a simplified SDP document.
type Session struct {
	Version  int
	Origin   string // full o= line value
	Session  string // s=
	ConnAddr string // from c= IN IP4 addr
	Timing   string // t=
	Media    []Media
}

// Media is an m= section with attributes.
type Media struct {
	Type     string   // application | audio
	Port     int
	Proto    string   // TCP/MRCPv2 | RTP/AVP
	Formats  []string // e.g. "1" or "0","8"
	Attrs    []Attr
	ConnAddr string // optional media-level c=
}

// Attr is a= name[:value].
type Attr struct {
	Name  string
	Value string // may be empty
}

func (a Attr) String() string {
	if a.Value == "" {
		return a.Name
	}
	return a.Name + ":" + a.Value
}

// Parse parses SDP text.
func Parse(text string) (*Session, error) {
	s := &Session{Version: 0}
	var cur *Media
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if len(line) < 2 || line[1] != '=' {
			return nil, fmt.Errorf("bad sdp line %q", line)
		}
		typ, val := line[0], line[2:]
		switch typ {
		case 'v':
			s.Version, _ = strconv.Atoi(val)
		case 'o':
			s.Origin = val
		case 's':
			s.Session = val
		case 'c':
			addr := parseConnAddr(val)
			if cur == nil {
				s.ConnAddr = addr
			} else {
				cur.ConnAddr = addr
			}
		case 't':
			s.Timing = val
		case 'm':
			m, err := parseMedia(val)
			if err != nil {
				return nil, err
			}
			s.Media = append(s.Media, m)
			cur = &s.Media[len(s.Media)-1]
		case 'a':
			if cur == nil {
				continue
			}
			cur.Attrs = append(cur.Attrs, parseAttr(val))
		}
	}
	return s, nil
}

func parseConnAddr(val string) string {
	// IN IP4 1.2.3.4
	parts := strings.Fields(val)
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

func parseMedia(val string) (Media, error) {
	parts := strings.Fields(val)
	if len(parts) < 3 {
		return Media{}, fmt.Errorf("bad m= %q", val)
	}
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return Media{}, err
	}
	m := Media{
		Type:  parts[0],
		Port:  port,
		Proto: parts[2],
	}
	if len(parts) > 3 {
		m.Formats = parts[3:]
	}
	return m, nil
}

func parseAttr(val string) Attr {
	if i := strings.IndexByte(val, ':'); i >= 0 {
		return Attr{Name: val[:i], Value: val[i+1:]}
	}
	return Attr{Name: val}
}

// Attr gets first attribute by name.
func (m *Media) Attr(name string) string {
	for _, a := range m.Attrs {
		if strings.EqualFold(a.Name, name) {
			return a.Value
		}
	}
	return ""
}

// HasAttr reports presence.
func (m *Media) HasAttr(name string) bool {
	for _, a := range m.Attrs {
		if strings.EqualFold(a.Name, name) {
			return true
		}
	}
	return false
}

// Resource returns a=resource value.
func (m *Media) Resource() string {
	return m.Attr("resource")
}

// Encode builds SDP text with CRLF.
func (s *Session) Encode() string {
	var b strings.Builder
	fmt.Fprintf(&b, "v=%d\r\n", s.Version)
	fmt.Fprintf(&b, "o=%s\r\n", s.Origin)
	if s.Session == "" {
		s.Session = "-"
	}
	fmt.Fprintf(&b, "s=%s\r\n", s.Session)
	if s.ConnAddr != "" {
		fmt.Fprintf(&b, "c=IN IP4 %s\r\n", s.ConnAddr)
	}
	if s.Timing == "" {
		s.Timing = "0 0"
	}
	fmt.Fprintf(&b, "t=%s\r\n", s.Timing)
	for _, m := range s.Media {
		fmt.Fprintf(&b, "m=%s %d %s", m.Type, m.Port, m.Proto)
		for _, f := range m.Formats {
			b.WriteByte(' ')
			b.WriteString(f)
		}
		b.WriteString("\r\n")
		if m.ConnAddr != "" {
			fmt.Fprintf(&b, "c=IN IP4 %s\r\n", m.ConnAddr)
		}
		for _, a := range m.Attrs {
			fmt.Fprintf(&b, "a=%s\r\n", a.String())
		}
	}
	return b.String()
}

// ControlMedia returns first TCP/MRCPv2 media.
func (s *Session) ControlMedia() *Media {
	for i := range s.Media {
		if s.Media[i].Type == "application" && strings.Contains(s.Media[i].Proto, "MRCPv2") {
			return &s.Media[i]
		}
	}
	return nil
}

// AudioMedia returns first audio media.
func (s *Session) AudioMedia() *Media {
	for i := range s.Media {
		if s.Media[i].Type == "audio" {
			return &s.Media[i]
		}
	}
	return nil
}
