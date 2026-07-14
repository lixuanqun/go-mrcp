# UniMRCP → go-mrcp module mapping

Reference: https://unimrcp.org/ and UniMRCP source layout.

| UniMRCP module | Role | go-mrcp package |
|----------------|------|-----------------|
| `mrcp` | Message, parser, resource defs | `mrcp/`, `internal/parser/` |
| `mrcpv2-transport` | TCP framing, channel mux | `internal/transport/` |
| `mrcp-signaling` + Sofia-SIP | SIP/SDP session | `internal/signaling/` (sipgo) |
| `mpf` | Media processing / RTP | `internal/media/` |
| `mrcp-engine` | Pluggable engines | `engine/` |
| `mrcp-server` | Session orchestration | `server/` |
| `libunimrcpserver` | Deployable server | `cmd/gomrcpd/` |

Design notes borrowed from UniMRCP (not a C port):

- Async session objects keyed by SIP Call-ID / dialog.
- One TCP connection may carry multiple MRCP channels (Channel-Identifier).
- Engines are interfaces; protocol stack never embeds vendor ASR/TTS.
- Media ports allocated from a pool, released on BYE.

FreeSWITCH uses the **client** side (`mod_unimrcp` → UniMRCP client stack).  
go-mrcp implements the **server** side only for v2.
