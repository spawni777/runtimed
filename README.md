# Project Runtimed

Runtimed is a Go networking stack (fork and continuation of prior work under different branding). Linux release binaries are named **`runtimed-linux-amd64`** and **`runtimed-linux-arm64`**.

## Requirements

- [Go](https://go.dev/dl/) matching the `go` / `toolchain` version in `go.mod`.

## Build

From the repository root (`module github.com/xtls/runtimed-core`), build from **`main/`** and write artifacts next to it (parent directory):

**Linux amd64 (static binary):**

```bash
cd main
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../runtimed-linux-amd64 -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .
```

**Linux arm64 (static binary):**

```bash
cd main
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../runtimed-linux-arm64 -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .
```

**Windows (example):**

```bash
cd main
go build -o runtimed.exe -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .
```

Install the binary wherever you keep system tools; optional geo or other data files are loaded according to your configuration.

## License

See [LICENSE](LICENSE).
