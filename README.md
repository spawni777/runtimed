# Project Runtimed

Runtimed is a Go networking stack (fork and continuation of prior work under different branding). This repository builds the **`runtimed`** CLI.

## Requirements

- [Go](https://go.dev/dl/) matching the `go` / `toolchain` version in `go.mod`.

## Build

From the repository root (`module github.com/xtls/runtimed-core`):

**Linux (static binary, typical server build):**

```bash
cd main
CGO_ENABLED=0 go build -o runtimed -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .
```

**Windows (example):**

```bash
cd main
go build -o runtimed.exe -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .
```

Install the binary wherever you keep system tools; optional geo or other data files are loaded according to your configuration.

## License

See [LICENSE](LICENSE).
