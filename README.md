# Project Runtimed

Runtimed is a Go networking stack (fork and continuation of prior work under different branding). Linux release binaries are named **`runtimed-linux-amd64`** and **`runtimed-linux-arm64`**.

## Requirements

- [Go](https://go.dev/dl/) matching the `go` / `toolchain` version in `go.mod`.

## Build

From the repository root (`module runtimed.local/core/module-v1`), build from **`main/`** and write artifacts next to it (parent directory):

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

### Build with Docker (no local Go toolchain)

If you don't want to install Go locally, build inside an official Go image. From the repository root:

```bash
docker run --rm -v "$PWD":/src \
  -v runtimed-modcache:/go/pkg/mod \
  -v runtimed-gocache:/root/.cache/go-build \
  -w /src golang:1.26 \
  bash -c 'cd main && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o ../runtimed-linux-amd64 \
    -trimpath -buildvcs=false -ldflags="-s -w -buildid=" .'
```

The same command with `GOARCH=arm64` produces `runtimed-linux-arm64`. Named volumes `runtimed-modcache` / `runtimed-gocache` make repeat builds fast.

### Repository layout

- `main/` — CLI entrypoint (`package main`).
- `app/`, `common/`, `core/`, `features/`, `proxy/`, `transport/` — library packages.
- `third_party/` — locally vendored dependencies referenced via `replace` directives in `go.mod`. Standard `go build` picks them up transparently; no extra fetch step is required.

Install the binary wherever you keep system tools; optional geo or other data files are loaded according to your configuration.

## License

See [LICENSE](LICENSE).
