# Development plan (Chinese)

本文件与根目录 [ROADMAP.md](../ROADMAP.md) 同步，面向中文贡献者。

## 目标

实现纯 Go 的 **MRCPv2 Server**，对接 FreeSWITCH `mod_unimrcp`，并提供可插拔 ASR/TTS 引擎。

## 已完成

0. 规范阅读与 UniMRCP 分层映射、SDP fixture  
1. MRCP 编解码与 TCP 传输  
2. SIP/SDP 会话建立  
3. RTP 收流（ASR）  
4. speechrecog 常用方法 + mock 引擎  
5. speechsynth + RTP 发流（mock）  

## 进行中 / 待办

6. 真实引擎适配、运维指标、文档与 CI  
7. 互通矩阵与生产硬化（TLS、NAT、re-INVITE）  
8. 可选接入 sipgo、更多资源类型  

## 欢迎参与的方向

- 提供真实 FreeSWITCH 抓包（SDP + MRCP）作为 fixture  
- 实现流式 ASR/TTS HTTP/gRPC 适配器  
- 完善 dialplan 与联调文档  
- 改进 CI 与 Go Report Card 健康度  

详情与英文勾选列表见 [ROADMAP.md](../ROADMAP.md)。
