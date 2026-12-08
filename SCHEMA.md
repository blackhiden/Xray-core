# Schema

This Go networking project does not contain a central application database in this repository. Its persisted and exchanged data structures are primarily protocol and configuration structures.

## Configuration

Configuration is parsed in `infra/conf/` and converted into runtime structures under `core/` and `app/`. Compatibility is tested through package and integration tests rather than a database migration system.

## Protocol Data

Protocol-specific frames, sessions, routing data, and transport metadata are represented in `proxy/`, `transport/`, `app/`, and `common/`. Their concrete layouts are defined near each implementation and are not centralized here.
