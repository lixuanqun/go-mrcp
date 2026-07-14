# Contributing to go-mrcp

Thanks for your interest! This project is early; careful, well-tested contributions have outsized impact.

## Ways to help

| Contribution | Why it matters |
|--------------|----------------|
| FreeSWITCH interop traces | SDP/MRCP dumps beat speculation |
| Protocol / parser fixes | Correctness is the product |
| Engine adapters | Makes the server useful in production |
| Docs & dialplan examples | Lowers onboarding cost |
| CI / tooling | Keeps main healthy |

Check [ROADMAP.md](ROADMAP.md) for `help wanted` items.

## Development setup

```bash
git clone https://github.com/lixuanqun/go-mrcp.git
cd go-mrcp
go test ./...
```

Requirements: **Go 1.21+**.

Optional FreeSWITCH lab: see `deploy/freeswitch/`.

## Coding guidelines

- Keep packages focused; prefer small PRs
- Public APIs under `mrcp/`, `server/`, `engine/` — treat as semver-sensitive once we tag `v0.x`
- `internal/` is fair game but document behavior changes in the PR
- Match existing style; run `gofmt` / `go test ./...`
- Add table-driven tests for codec/SDP/media edge cases
- Do not commit secrets, large pcaps, or `bin/` artifacts

### Protocol changes

When changing wire behavior:

1. Cite RFC 6787 section or observed UniMRCP/FreeSWITCH behavior
2. Add a fixture under `testdata/` when possible
3. Describe compatibility impact in the PR

## Pull request process

1. Fork the repo and create a branch: `fix/…`, `feat/…`, `docs/…`
2. For non-trivial work, open an issue first
3. Ensure `go test ./...` passes
4. Fill in the PR description: problem, approach, test plan
5. Maintainers may ask for interop evidence on SIP/MRCP changes

## Issue reports

Please include:

- go-mrcp commit / version
- FreeSWITCH + `mod_unimrcp` versions (if interop)
- Anonymized SDP offer/answer and MRCP messages
- Expected vs actual behavior

## Code of conduct

Be respectful and constructive. Harassment or bad-faith behavior will not be tolerated. (Formal CoC may be added later; Apache Way / OSS norms apply.)

## License

By contributing, you agree that your contributions are licensed under the **Apache License 2.0**.
