# go

A collection of Go libraries.

## Layout

- `lib/` — reusable packages: application scaffolding, structured logging,
  property resolution (flags, environment, files, secrets), compression, YAML,
  Google Pub/Sub helpers, encryption and secret handling
- `screentime/` — separate module: a daemon that meters one shared pool of
  screen time across a household's devices and enforces the daily budget
- `scripts/` — local CI helper (`scripts/ci-local.sh` mirrors the CI jobs)
- `.github/` — CI configuration (GitHub Actions)

Code built on these libraries lives in a private repository; nothing here
depends on it.

## Modules

| Path | Module |
| --- | --- |
| `/` | `github.com/walterjwhite/go` |
| `/screentime` | `github.com/walterjwhite/go/screentime` |

## Build & test

```sh
go build ./...
go vet ./...
go test ./...

cd screentime && go build ./... && go test ./...
```

No package here uses cgo, so the build needs nothing beyond the Go toolchain.

## License

BSD 3-Clause — see [LICENSE](LICENSE).
