# Code Graph

## Package Entry Points

- `main/` provides executable entry points.
- `core/` assembles configuration and runtime features.
- `app/` provides concrete application features.
- `proxy/` implements inbound and outbound protocols.
- `transport/` implements network transports.
- `features/` defines runtime feature contracts.
- `common/` contains reusable primitives.
- `infra/conf/` handles configuration parsing and conversion.

## Typical Data Flow

1. `main/` starts the process and loads configuration.
2. `core/` creates and registers runtime components.
3. `app/` routing and service components coordinate traffic.
4. `proxy/` accepts or establishes protocol connections.
5. `transport/` carries protocol streams over network links.

## Tests

Package-level tests live beside implementation packages. Integration coverage is collected under `testing/`, with additional test support in package-specific `*_test.go` files.
