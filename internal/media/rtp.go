// Package media implements minimal RTP audio receive/send for MRCPv2.
package media

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"
)

// Payload types.
const (
	PayloadPCMU = 0
	PayloadPCMA = 8
)

// Packet is a parsed RTP packet.
type Packet struct {
	Version        byte
	Padding        bool
	Extension      bool
	Marker         bool
	PayloadType    byte
	SequenceNumber uint16
	Timestamp      uint32
	SSRC           uint32
	Payload        []byte
}

// ParseRTP parses a UDP datagram as RTP.
func ParseRTP(b []byte) (*Packet, error) {
	if len(b) < 12 {
		return nil, fmt.Errorf("rtp too short")
	}
	p := &Packet{
		Version:        b[0] >> 6,
		Padding:        b[0]&0x20 != 0,
		Extension:      b[0]&0x10 != 0,
		Marker:         b[1]&0x80 != 0,
		PayloadType:    b[1] & 0x7f,
		SequenceNumber: binary.BigEndian.Uint16(b[2:4]),
		Timestamp:      binary.BigEndian.Uint32(b[4:8]),
		SSRC:           binary.BigEndian.Uint32(b[8:12]),
	}
	cc := int(b[0] & 0x0f)
	off := 12 + cc*4
	if p.Extension {
		if len(b) < off+4 {
			return nil, fmt.Errorf("rtp ext truncated")
		}
		extLen := int(binary.BigEndian.Uint16(b[off+2:off+4])) * 4
		off += 4 + extLen
	}
	if off > len(b) {
		return nil, fmt.Errorf("rtp header truncated")
	}
	p.Payload = append([]byte(nil), b[off:]...)
	return p, nil
}

// BuildRTP builds a minimal RTP packet.
func BuildRTP(pt byte, seq uint16, ts, ssrc uint32, marker bool, payload []byte) []byte {
	b := make([]byte, 12+len(payload))
	b[0] = 0x80
	b[1] = pt
	if marker {
		b[1] |= 0x80
	}
	binary.BigEndian.PutUint16(b[2:4], seq)
	binary.BigEndian.PutUint32(b[4:8], ts)
	binary.BigEndian.PutUint32(b[8:12], ssrc)
	copy(b[12:], payload)
	return b
}

// Handler receives audio payloads.
type Handler func(pt byte, payload []byte)

// Endpoint is a UDP RTP socket.
type Endpoint struct {
	Conn     *net.UDPConn
	Local    *net.UDPAddr
	Remote   *net.UDPAddr
	Handler  Handler
	SSRC     uint32
	PayloadT byte

	mu     sync.Mutex
	seq    uint16
	ts     uint32
	closed bool
}

// Listen opens a UDP socket on host:0 or host:port.
func Listen(host string, port int) (*Endpoint, error) {
	addr := &net.UDPAddr{IP: net.ParseIP(host), Port: port}
	if host == "" || host == "0.0.0.0" || host == "auto" {
		addr.IP = net.IPv4zero
	}
	c, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, err
	}
	la := c.LocalAddr().(*net.UDPAddr)
	ep := &Endpoint{
		Conn:     c,
		Local:    la,
		SSRC:     uint32(time.Now().UnixNano() & 0xffffffff),
		PayloadT: PayloadPCMU,
		seq:      1,
	}
	return ep, nil
}

// Port returns local UDP port.
func (e *Endpoint) Port() int {
	return e.Local.Port
}

// SetRemote sets the peer address for sending.
func (e *Endpoint) SetRemote(ip string, port int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Remote = &net.UDPAddr{IP: net.ParseIP(ip), Port: port}
}

// StartRecv loops reading RTP until Close.
func (e *Endpoint) StartRecv() {
	buf := make([]byte, 2048)
	for {
		e.mu.Lock()
		closed := e.closed
		e.mu.Unlock()
		if closed {
			return
		}
		_ = e.Conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, addr, err := e.Conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return
		}
		e.mu.Lock()
		if e.Remote == nil {
			e.Remote = addr
		}
		h := e.Handler
		e.mu.Unlock()
		pkt, err := ParseRTP(buf[:n])
		if err != nil {
			continue
		}
		if h != nil {
			h(pkt.PayloadType, pkt.Payload)
		}
	}
}

// Send writes one RTP packet to remote.
func (e *Endpoint) Send(payload []byte, marker bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Remote == nil {
		return fmt.Errorf("no remote rtp address")
	}
	pkt := BuildRTP(e.PayloadT, e.seq, e.ts, e.SSRC, marker, payload)
	e.seq++
	e.ts += uint32(len(payload)) // 8kHz PCMU: samples == bytes
	_, err := e.Conn.WriteToUDP(pkt, e.Remote)
	return err
}

// Close shuts down the endpoint.
func (e *Endpoint) Close() error {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return e.Conn.Close()
}

// Pool allocates RTP ports in [min,max].
type Pool struct {
	Host string
	Min  int
	Max  int
	mu   sync.Mutex
	next int
}

// Acquire listens on next free port in range.
func (p *Pool) Acquire() (*Endpoint, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Min == 0 {
		p.Min = 40000
	}
	if p.Max == 0 {
		p.Max = 40100
	}
	if p.next < p.Min || p.next > p.Max {
		p.next = p.Min
	}
	start := p.next
	for {
		ep, err := Listen(p.Host, p.next)
		p.next++
		if p.next > p.Max {
			p.next = p.Min
		}
		if err == nil {
			return ep, nil
		}
		if p.next == start {
			return nil, fmt.Errorf("rtp port pool exhausted")
		}
	}
}

// PCMUSilence returns n bytes of PCMU silence.
func PCMUSilence(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 0xFF
	}
	return b
}
