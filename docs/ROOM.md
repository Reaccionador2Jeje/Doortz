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

Dependency values currently support an exact version or `*` (any installed version).
Dependencies must already be installed locally or globally; Room does not download them
from a registry yet.

## Commands

- `room init [directory]`
- `room resolve [directory]` — resolve installed dependencies and write `room.lock`
- `room build [directory]` — resolve dependencies, write the lockfile and create a `.room` archive
- `room install <directory-or-file.room> [-g]`
- `room uninstall <name> [-g]`
- `room list [-g]`
- `room info [directory]`

Local packages are stored in `.room/packages` in the current project.
Global packages are stored in `~/.room/packages`.

## Lockfile

Room writes a deterministic `room.lock` containing the resolved package name, version,
source location and SHA-256 checksum of each dependency. The resolver walks transitive
dependencies, checks version constraints and detects dependency cycles. The lockfile
format is versioned so future Room releases can evolve it safely.

## Current scope

Room creates ZIP-based `.room` source archives and installs local directories or archives.
It does not yet perform native compilation, remote registry downloads, package search,
publishing, or automatic dependency installation.

The future Room Registry is designed as an independently deployable service.
