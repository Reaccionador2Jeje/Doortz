# Room

Room is Doortz's official package manager and lives in the Doortz repository.

## Manifest

Each package contains `room.toml` with a `[package]` section and a `[build]` section.
Dependencies are declared under `[dependencies]`.

## Commands

- `room init [directory]`
- `room build [directory]`
- `room install <directory-or-file.room> [-g]`
- `room uninstall <name> [-g]`
- `room list [-g]`
- `room info [directory]`

Local packages are stored in `.room/packages` in the current project.
Global packages are stored in `~/.room/packages`.

## v0.1 scope

Room creates ZIP-based `.room` source archives with SHA-256 checksums and installs
local directories or archives. It does not yet perform native compilation, resolve
remote dependencies, search a registry, or publish packages.

The future Room Registry is designed as an independently deployable service.
