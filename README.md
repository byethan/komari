# Komari

[中文](README_zh-cn.md) · [Dashboard](https://github.com/byethan/komari-web) · [Agent](https://github.com/byethan/komari-agent)

Independently maintained distribution of the Komari server monitor. Version numbers refer to this distribution. The original authors' MIT licenses and third-party notices are retained.

## Install

Use the [release assets](https://github.com/byethan/komari/releases/latest) for Linux amd64 or arm64. Check the files against `SHA256SUMS`. Run the matching executable with the `server` argument in a dedicated working directory. Protect the initial credentials and keep the listener behind an authenticated administrative setup with TLS.

For containers use the immutable GHCR reference in `image.txt`. Persist `/app/data` with owner `65532:65532`. A read-only root filesystem also needs writable `/app/cache` and `/tmp`. Back up the entire data directory, configuration and previous image before upgrading. Restore all three together when rolling back a migration.

## Build

Install Git, Node.js 22.18+ (22.x), npm, Go as specified in go.mod and a C compiler.

```sh
bash scripts/prepare-web.sh
go test -tags "nomsgpack sqlite_omit_load_extension" ./...
go build -trimpath -tags "nomsgpack sqlite_omit_load_extension" -o komari .
```

The dashboard revision is locked in `frontend.lock`. To reuse an existing checkout, pass its path relative to this repository to the script. Only tracked files from the pinned commit are packaged. Releases are dispatched manually from main. The workflow also records the dashboard commit and image digest.

## Notifications

For upgraded databases with existing weekly reports and CPU rules, set `KOMARI_LEGACY_NOTIFY=1` to continue using them. Disable this option before configuring equivalent plugins to avoid duplicates. These legacy rules have no editor in the new dashboard. Marketplace sources are empty by default. Review any previously saved sources separately. New enrollment commands disable remote control by default.

Keep credentials, backups, logs and deployment configuration outside the repository. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
