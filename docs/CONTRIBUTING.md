# Contributing to olfoxOS and O-foxOS

## Before opening a change

1. Read the documentation index and implementation-status report.
2. Identify whether the change affects the consumer edition, shared base, source-only O-foxOS kit, website or a device profile.
3. Open an issue for architectural changes, new permissions, partition changes, kernel policy changes and new third-party dependencies.
4. Avoid mixing a broad formatting pass with behavior changes.

## Development checks

```sh
go test ./...
go test -race ./...
go vet ./...
./scripts/validate.sh
cmake -S sdk -B build/sdk -G Ninja -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/sdk --parallel
ctest --test-dir build/sdk --output-on-failure
```

Run the package build before changing release packaging:

```sh
./scripts/package-devkit.sh
```

## Security-sensitive changes

Changes to app permissions, system services, storage, boot, recovery, update metadata, cryptography and network-facing server code require negative tests. Show what an unprivileged user or app cannot do, not only the successful path. Never add a generic root command endpoint.

## Documentation requirements

Every feature document must include purpose, user-visible behavior, current status, prerequisites, security boundary, test evidence and known limitations. Mark a prototype as a prototype. If hardware testing was not performed, say so.

## Release rules

Only maintainers should create release tags. Stable releases require signed artifacts and the qualification gates in `DAILY-DRIVER-QUALIFICATION.md`. Do not add fake downloads or point a release button at a source archive when a real image is not available.

## Licensing

Keep copyright and license notices intact. Add new upstream components to `docs/THIRD-PARTY.md` with source URL, version, license and whether the component is modified.
