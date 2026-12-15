# Room

Room is Doortz's official package manager and lives in the Doortz repository.

## Manifest

Each package contains `room.toml`:

```toml
[package]
name = "my-app"
version = "1.0.0"
description = "A Doortz package"
authors = ["AtDev"]
language = "doortz"

[build]
entry = "src/main.dor"
output = "build"

[dependencies]
base-library = "1.2.3"
another-library = "*"
```

Dependency values currently support an exact version or `*`. The resolver checks dependencies already installed locally or globally and writes a deterministic `room.lock`.

## Commands

- `room init [directory]`
- `room resolve [directory]`
- `room build [directory]`
- `room install <path-or-package> [-g]` — local path/archive, or package name from the configured registry
- `room uninstall <name> [-g]`
- `room list [-g]`
- `room info [directory]`
- `room search <query>`
- `room login <token>`
- `room publish [directory]`

Registry URL is configured with `ROOM_REGISTRY_URL`. If unset, Room uses `http://127.0.0.1:8080`. Login stores the token in `~/.room/credentials` with owner-only permissions (0600). Do not share this token or commit it to source control.

## Running the registry

The repository includes a self-hostable Go registry service:

```sh
ROOM_REGISTRY_TOKEN="replace-with-a-long-random-secret" go run ./cmd/room-registry --listen :8080 --data ./room-registry-data
```

The service provides:
- `GET /health`
- `GET /v1/packages?q=term`
- `GET /v1/packages/{name}`\n- `GET /v1/packages/{name}/versions` — release history for the web catalog
- `GET /v1/packages/{name}/{version}/download`
- `POST /v1/packages` (Bearer token; multipart upload)

Publishing validates the ZIP archive, checks that its root `room.toml` matches the submitted package name and version, limits compressed uploads to 32 MiB and expanded content to 64 MiB, and refuses to overwrite an existing version. The registry returns a SHA-256 digest; Room verifies the downloaded archive against it before installation. The registry stores package archives and metadata on its configured filesystem.

For a client:

```sh
export ROOM_REGISTRY_URL="https://your-registry.example"
room login YOUR_REGISTRY_TOKEN
room search animation
room install animation
room install animation -g
room publish
```

The web catalog is in `web/room-registry`. It can be served as a static site; enter the deployed registry URL in its connection panel or use `?api=https://your-registry.example`. The API supports public browser GET requests with CORS. The catalog is read-only and never handles publishing tokens. The registry is a deployable service, not a hosted public endpoint yet. You must deploy it and configure durable storage and a strong private token before other users can access it. The included filesystem backend is intended for a persistent-volume deployment; ephemeral hosting storage will lose published packages.

## Storage and package format

Local packages are stored in `.room/packages`; global packages are stored in `~/.room/packages`. Room archives are ZIP-based `.room` source packages. Native compilation and automatic fetching of dependencies during `room resolve` are not implemented yet.
