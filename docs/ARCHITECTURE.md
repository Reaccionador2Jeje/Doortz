# Architecture

This is a single-repository language ecosystem.

- `cmd/doortz`: Doortz CLI and interpreter.
- `cmd/room`: Room package-manager CLI.
- `internal/room`: package manifest, archive builder and installer.
- `internal/doortz`: reserved for the evolving language engine.
- `registry/`: reserved for the independently deployable Room Registry.

Room's v0.1 build command creates source archives, not native executables. Native
compilation will be integrated after Doortz defines a stable compiler interface.
