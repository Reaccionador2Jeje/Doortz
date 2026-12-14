# Doortz

**Doortz** is AtDev's behavior-oriented programming language. Its official package manager, **Room**, is developed in this same repository.

> Define entities. Give them states. Make them react.

## Monorepo layout

- `cmd/doortz` — Doortz interpreter CLI
- `cmd/room` — Room package-manager CLI
- `internal/doortz` — language runtime
- `internal/room` — manifests, package archives and installation
- `examples` — example programs and packages
- `docs` — architecture and language documentation

## Build

Requires Go 1.23 or newer.

```sh
go build -o doortz ./cmd/doortz
go build -o room ./cmd/room
```

## Run Doortz

```sh
./doortz run examples/door.dor
```

## Use Room

```sh
./room init my-package
cd my-package
../room build
../room install .
../room list
../room install ../some-package -g
../room list -g
```

Local packages are installed in `.room/packages` under the current working directory.
Global packages are installed in `~/.room/packages`, without administrator privileges.

## Current implementation scope

Room v0.1 creates distributable `.room` ZIP archives with SHA-256 checksums and supports
local-directory/archive installation. It does not yet provide native compilation,
dependency resolution from a remote registry, package search, or publishing.
Native compilation will be connected through a stable Doortz compiler interface.
The Room Registry will be a separately deployable service in a future milestone.

## License

MIT
