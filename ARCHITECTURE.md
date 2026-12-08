# Architecture

Xray-core is a Go monorepo implementing Xray proxy protocols and networking primitives.

## Main Areas

- `app/`: application-layer components such as routing, proxies, reverse services, and observability.
- `common/`: shared utilities and low-level abstractions.
- `main/`: command-line entry point and executable assembly.
- `infra/`: platform and build infrastructure.
- `transport/`: transport implementations and stream management.
- `proxy/`: inbound and outbound protocol implementations.
- `features/`: feature interfaces and dependency-oriented components.
- `core/`: core runtime and component registration.
- `testing/`: integration and test support.

## Runtime Shape

Configuration is loaded and converted into runtime features by `core/` and `app/`. Protocol inbound/outbound implementations in `proxy/` interact through transport and common abstractions. Feature interfaces are composed at startup rather than implementing a monolithic process.

## Build and Release

Go packages are built from the repository root. Release branches use the repository's Git Flow configuration. The default main branch is `main`, and the active development branch in this checkout is `dev`.
