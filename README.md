# Doortz

**Doortz** is AtDev's behavior-oriented programming language. Its official package manager, **Room**, is developed in this same repository.

> Define entities. Give them states. Make them react.

## Monorepo layout

- `cmd/doortz` — Doortz interpreter CLI
- `cmd/room` — Room package-manager CLI
- `cmd/room-registry` — self-hostable package registry
- `internal/room` — manifests, package archives, dependency resolution and installation
- `internal/registry` — registry HTTP API
- `web/room-registry` — static Room package catalog
- `examples` — example programs and packages
- `docs` — architecture and language documentation

## Build

Requires Go 1.23 or newer.

```sh
go build -o doortz ./cmd/doortz
go build -o room ./cmd/room
go build -o room-registry ./cmd/room-registry
```

## Run Doortz

```sh
./doortz run examples/door.dor
```

## Language\n\nThe interpreter supports behavior declarations, event handlers, instances, state access, variables, integer arithmetic, strings, booleans, and expression output. See [Language Guide](docs/LANGUAGE.md).\n\n```sh\ngo run ./cmd/doortz run examples/expressions.dor\n```\n\n## Use Room

```sh
./room init my-package
cd my-package
../room build
../room install .
../room list
```

Local packages are installed in `.room/packages` under the current working directory. Global packages are installed in `~/.room/packages`, without administrator privileges.

## Room Registry

Room includes a self-hostable package registry API and a static web catalog in `web/room-registry`. The catalog supports package search, package details, version history, and copyable install commands. Configure its API URL in the page; the catalog is read-only and never stores publishing credentials.

Start the registry:

```sh
ROOM_REGISTRY_TOKEN="use-a-long-private-token" ./room-registry --listen :8080 --data ./room-registry-data
```

See [Room documentation](docs/ROOM.md) for API routes, publishing, and deployment requirements. The registry is deployable but is not hosted publicly by this repository. Use persistent storage and HTTPS for a public deployment.

## Current implementation scope

Room creates distributable `.room` source archives, resolves dependencies already installed locally or globally, writes a deterministic lockfile, and supports local and registry-based package installation. The registry supports search, metadata, version history, downloads, and authenticated publishing. Native compilation and automatic remote dependency resolution are not implemented yet.

## License

MIT
