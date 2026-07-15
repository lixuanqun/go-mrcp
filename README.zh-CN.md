# go-mrcp

[![License](https://img.shields.io/badge/License-BSD_2--Clause-orange.svg)](LICENSE)

纯 Go 实现的 **MRCPv2 Server**（[RFC 6787](https://datatracker.ietf.org/doc/html/rfc6787)），目标对接 FreeSWITCH [`mod_unimrcp`](https://github.com/freeswitch/mod_unimrcp)。

英文主文档：[README.md](README.md) · 路线图：[ROADMAP.md](ROADMAP.md) · 贡献指南：[CONTRIBUTING.md](CONTRIBUTING.md)

## 为什么做这个项目？

业界 MRCP 栈以 C/C++（如 UniMRCP）为主。Go 团队做 IVR、呼叫中心、AI 语音网关时，往往只能 CGO 封装。

go-mrcp 希望提供：

- 可嵌入的 **MRCPv2 服务端**
- **可插拔 ASR/TTS 引擎**接口
- 以 FreeSWITCH `mod_unimrcp` 为第一互通目标
- 清晰的包边界与公开路线图，方便社区参与

## 当前状态

早期实验阶段：协议内核、SIP/SDP、RTP、mock 引擎与单测已打通。生产级能力（TLS、NAT、完整头字段、真实引擎适配）见 [ROADMAP.md](ROADMAP.md)。

## 快速开始

```bash
git clone https://github.com/lixuanqun/go-mrcp.git
cd go-mrcp
go test ./...
go run ./cmd/gomrcpd -host 127.0.0.1 -sip 0.0.0.0:8060 -mrcp 0.0.0.0:1544
```

FreeSWITCH 配置样例见 `deploy/freeswitch/`。

## 参与贡献

欢迎提 Issue（尤其是互通抓包）、文档和 PR。建议先看 [CONTRIBUTING.md](CONTRIBUTING.md) 与路线图中的 “Help wanted” 项。

## 许可证

[BSD 2-Clause License](LICENSE)
