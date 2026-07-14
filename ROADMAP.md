# Roadmap

This document is the living development plan for **go-mrcp**.  
Status legend: `done` · `in progress` · `planned` · `help wanted`

## North star

Ship a reliable **MRCPv2 server in pure Go** that FreeSWITCH `mod_unimrcp` (and other UniMRCP clients) can use for ASR/TTS, with clean engine plugins for modern speech APIs.

## Phase overview

| Phase | Theme | Status |
|-------|--------|--------|
| 0 | Spec study, UniMRCP mapping, SDP fixtures | done |
| 1 | MRCP message codec + TCP transport | done |
| 2 | SIP/SDP session (INVITE ↔ Answer) | done |
| 3 | RTP receive (ASR media) | done |
| 4 | `speechrecog` methods/events + mock engine | done |
| 5 | `speechsynth` + RTP send | done (mock) |
| 6 | Real engine adapters, ops, FS samples | in progress |
| 7 | Hardening & interop matrix | planned |
| 8 | Optional sipgo integration / TLS / scale | planned |

## Detailed backlog

### Interoperability (highest value)

- [ ] End-to-end lab guide: FreeSWITCH + go-mrcp on one LAN (`help wanted`)
- [ ] Capture and commit more real `mod_unimrcp` SDP/MRCP traces as fixtures
- [ ] Validate `play_and_detect_speech` / `speak` against mock engine
- [ ] Document NAT / `rtp-ip` / firewall pitfalls for TTS

### Protocol completeness

- [ ] Header folding / more torture cases (RFC 4475 style edge cases)
- [ ] `TCP/TLS/MRCPv2` control channel
- [ ] re-INVITE add/remove resources
- [ ] Broader method coverage: `INTERPRET`, `PAUSE`/`RESUME`, barge-in
- [ ] DTMF / recorder resources (later)

### Engines

- [x] `engine.MockFactory`
- [x] `engine/httpasr` stub
- [ ] gRPC / WebSocket ASR streaming adapter (`help wanted`)
- [ ] TTS adapters (HTTP chunked / streaming) (`help wanted`)
- [ ] Example: local Whisper / cloud vendor README

### Media

- [x] PCMU/PCMA 8 kHz
- [ ] Simple jitter buffer / PLC
- [ ] Optional L16
- [ ] RTP port pool metrics & exhaustion alerts

### SIP

- [x] Minimal in-tree UAS (INVITE/ACK/BYE/OPTIONS)
- [ ] Optional backend using [sipgo](https://github.com/emiago/sipgo) for production SIP features
- [ ] TCP SIP robustness (message framing across reads)

### Project health (community)

- [ ] GitHub Actions CI (`go test`, `go vet`) (`help wanted`)
- [ ] Issue / PR templates
- [ ] Interop badge / compatibility table in README
- [ ] Tagged release `v0.1.0` after first FS lab success

## Non-goals (near term)

- MRCPv1 / RTSP
- Full media processing framework (codecs beyond telephony audio)
- Replacing UniMRCP client inside FreeSWITCH

## How to influence the roadmap

1. Open an issue with label ideas: `interop`, `engine`, `protocol`, `docs`
2. Comment on this file via PR if you can own a checklist item
3. Share anonymized pcap/SDP from your FreeSWITCH lab

Last updated: 2026-07-14
