# go-mrcp

[![License](https://img.shields.io/badge/License-BSD_2--Clause-orange.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/lixuanqun/go-mrcp.svg)](https://pkg.go.dev/github.com/lixuanqun/go-mrcp)
[![Go Report Card](https://goreportcard.com/badge/github.com/lixuanqun/go-mrcp)](https://goreportcard.com/report/github.com/lixuanqun/go-mrcp)

**Pure Go MRCPv2 Server** — control speech resources (ASR / TTS) over the network, designed to interoperate with FreeSWITCH [`mod_unimrcp`](https://github.com/freeswitch/mod_unimrcp).

> Looking for Chinese docs? See [README.zh-CN.md](README.zh-CN.md) · Roadmap: [ROADMAP.md](ROADMAP.md) · Contribute: [CONTRIBUTING.md](CONTRIBUTING.md)

## Why go-mrcp?

Most production MRCP stacks are C/C++ (notably [UniMRCP](https://www.unimrcp.org/)). Go teams building IVR, contact-center, or AI voice gateways often end up wrapping native libraries.

**go-mrcp** aims to be:

- A **standards-based MRCPv2 server** ([RFC 6787](https://datatracker.ietf.org/doc/html/rfc6787))
- **Easy to embed** in Go services (pluggable ASR/TTS engines)
- **Practical to verify** against FreeSWITCH `mod_unimrcp`
- **Friendly for contributors** — clear package boundaries, fixtures, and a public roadmap

## Status

**Early / experimental.** The protocol core, SIP/SDP session setup, RTP media path, and mock engines work in automated tests. Production hardening (TLS control channel, NAT, full header coverage, real engine adapters) is in progress — see [ROADMAP.md](ROADMAP.md).

We welcome issues, interoperability traces, and PRs.

## Architecture

```text
FreeSWITCH (mod_unimrcp / UniMRCP client)
        │
        │  SIP INVITE + SDP
        ▼
┌───────────────────┐     TCP/MRCPv2      ┌────────────────┐
│  signaling (SIP)  │◄───────────────────►│  mrcp codec +  │
│  + SDP answer     │                     │  transport     │
└─────────┬─────────┘                     └───────┬────────┘
          │                                       │
          │              ┌────────────────────────┘
          ▼              ▼
     ┌──────────┐   ┌──────────┐   ┌─────────────────┐
     │ RTP media│──►│ server/  │──►│ engine.Recognizer│
     │ PCMU/A   │◄──│ session  │◄──│ / Synthesizer    │
     └──────────┘   └──────────┘   └─────────────────┘
```

| Package | Role |
|---------|------|
| [`mrcp/`](mrcp/) | Message types, encode/decode |
| [`internal/transport/`](internal/transport/) | TCP/MRCPv2 framing |
| [`internal/sdp/`](internal/sdp/) | Minimal SDP for MRCP attributes |
| [`internal/media/`](internal/media/) | RTP send/receive |
| [`internal/signaling/`](internal/signaling/) | SIP UAS (INVITE/ACK/BYE/OPTIONS) |
| [`server/`](server/) | Session orchestration |
| [`engine/`](engine/) | Pluggable ASR/TTS interfaces + mock |
| [`cmd/gomrcpd/`](cmd/gomrcpd/) | Runnable daemon |
| [`deploy/freeswitch/`](deploy/freeswitch/) | Profile + dialplan samples |
| [`docs/`](docs/) | RFC notes & UniMRCP mapping |

## Features (current)

- [x] MRCPv2 message codec (request / response / event)
- [x] TCP control channel (multi-channel ready)
- [x] SIP + SDP offer/answer for `TCP/MRCPv2` + audio
- [x] `speechrecog` path: RECOGNIZE, grammar, STOP, GET-RESULT + events
- [x] `speechsynth` path: SPEAK + RTP playout (mock)
- [x] RTP PCMU/PCMA (8 kHz)
- [x] Mock engine + HTTP ASR stub (`engine/httpasr`)
- [ ] TLS (`TCP/TLS/MRCPv2`), full NAT traversal, vendor engines — [roadmap](ROADMAP.md)

## Quick start

**Requirements:** Go 1.21+

```bash
git clone https://github.com/lixuanqun/go-mrcp.git
cd go-mrcp
go test ./...
go run ./cmd/gomrcpd -host 127.0.0.1 -sip 0.0.0.0:8060 -mrcp 0.0.0.0:1544
```

### FreeSWITCH

1. Copy [`deploy/freeswitch/mrcp_profiles/go-mrcp.xml`](deploy/freeswitch/mrcp_profiles/go-mrcp.xml) into `conf/mrcp_profiles/`
2. Set `server-ip` / `server-port` to your go-mrcp host (`8060`)
3. Load `mod_unimrcp` and point default ASR/TTS profiles to `go-mrcp`
4. Try dialplan snippets in [`deploy/freeswitch/dialplan_snippets.md`](deploy/freeswitch/dialplan_snippets.md)

```xml
<action application="play_and_detect_speech"
        data="ivr/ivr-say_name.wav detect:unimrcp:go-mrcp {start-input-timers=true}default"/>
```

## Embedding

```go
import (
    "github.com/lixuanqun/go-mrcp/engine"
    "github.com/lixuanqun/go-mrcp/server"
)

srv := server.New(server.Config{
    SIPHost:  "127.0.0.1",
    MRCPAddr: "0.0.0.0:1544",
    Factory:  &engine.MockFactory{ASRText: "yes"},
})
// Start MRCP TCP + SIP UAS — see cmd/gomrcpd
```

Implement `engine.Recognizer` / `engine.Synthesizer` to plug in your ASR/TTS backend.

## Interop & debugging

- Capture SIP/SDP + MRCP TCP with Wireshark; compare against fixtures in [`testdata/`](testdata/)
- Protocol notes: [`docs/RFC6787-NOTES.md`](docs/RFC6787-NOTES.md)
- UniMRCP mapping: [`docs/UNIMRCP-MAPPING.md`](docs/UNIMRCP-MAPPING.md)

When filing an interop bug, please attach anonymized SDP offer/answer and MRCP message dumps.

## Contributing

Contributions are welcome — bug reports, FreeSWITCH traces, docs, and code.

1. Read [CONTRIBUTING.md](CONTRIBUTING.md) and [ROADMAP.md](ROADMAP.md)
2. Open an issue for non-trivial changes
3. Keep PRs focused; add tests for protocol/media behavior
4. Run `go test ./...` before submitting

Good first areas: parser edge cases, SDP attribute coverage, engine adapters, dialplan examples, CI.

## License

Licensed under the [BSD 2-Clause License](LICENSE).

## Acknowledgments

- [RFC 6787](https://datatracker.ietf.org/doc/html/rfc6787) — MRCPv2
- [UniMRCP](https://www.unimrcp.org/) — reference architecture (not a port)
- [FreeSWITCH mod_unimrcp](https://github.com/freeswitch/mod_unimrcp) — primary interop target
- Inspired by the Go SIP ecosystem (e.g. [sipgo](https://github.com/emiago/sipgo))
