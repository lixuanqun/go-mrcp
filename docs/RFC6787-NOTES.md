# MRCPv2 (RFC 6787) Notes for go-mrcp Server

Scope: MRCPv2 only. Peer: FreeSWITCH `mod_unimrcp` (UniMRCP client).

## Session model

1. Client (FS) sends SIP INVITE with SDP offer.
2. Server answers with SDP that allocates:
   - Control: `m=application <tcp-port> TCP/MRCPv2 1`
   - Media: `m=audio <rtp-port> RTP/AVP <payloads>`
3. Client opens TCP to the answered control port and exchanges MRCP messages.
4. Media (RTP) flows separately; bound via `a=cmid` / `a=mid`.

## SDP rules (server answer)

| Attribute | Offer (client) | Answer (server) |
|-----------|----------------|-----------------|
| control `m=` port | usually `9` (discard) | real TCP listen port |
| `a=setup` | `active` (client connects) | `passive` (server listens) |
| `a=connection` | `new` | `new` |
| `a=resource` | `speechrecog` / `speechsynth` | echoed conceptually via channel |
| `a=channel` | absent | `<unique>@speechrecog` (required) |
| `a=cmid` | mid of audio | same mid linkage |

Example control answer line:

```
m=application 1544 TCP/MRCPv2 1
a=setup:passive
a=connection:new
a=channel:1A2B3C@speechrecog
a=cmid:1
```

## Message framing

- Start line + headers + CRLF + body of `Content-Length` octets.
- Types: request, response, event.
- Mandatory: `Channel-Identifier`, request-id in start line.
- Response status: `200`, `401` (IN-PROGRESS), etc. per method.

## speechrecog (ASR) hot path for mod_unimrcp

Methods: `SET-PARAMS`, `DEFINE-GRAMMAR`, `RECOGNIZE`, `STOP`, `GET-RESULT`  
Events: `START-OF-INPUT`, `RECOGNITION-COMPLETE`

## speechsynth (TTS) hot path

Methods: `SPEAK`, `STOP`  
Events: `SPEAK-COMPLETE`

## Codecs for FS profiles

Prefer `PCMU` (0) and `PCMA` (8) at 8 kHz, ptime 20 ms.
