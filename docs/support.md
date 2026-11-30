# Supported environments

This matrix is the release contract for Nodra 1.0. CI is expected to exercise the rows marked as tested; other combinations may work but are not release targets until added here.

| Component | Supported baseline | Verification |
| --- | --- | --- |
| Go toolchain | Go 1.27.3 or newer within the same language/module compatibility line | `go.mod`, test/vet/lint/module jobs |
| MyGo integration | MyGo 0.9.0 | `go.mod`, native examples and invalidation tests |
| Bridge client | Pages in MyGo's web views, which run ES modules; no Node or browser outside MyGo | `node --test bridge/client/nodra.test.mjs` on Node 24; the bridge's Go side in the race and vet matrix |
| Edit menu integration (`nativeui`) | MyGo 0.9.0: the keys on every platform, and on macOS the Edit menu following history | `nativeui` and `examples/mygo` UI-tester tests in the race and vet matrix |
| Operating systems | Linux, macOS, Windows | race and vet matrix |
| Architectures | `amd64` on Linux/macOS/Windows; native macOS arm64; pure-Go Linux and Windows arm64 builds | explicit native architecture checks and race/vet matrix on `ubuntu-latest`, `macos-26-intel`, `macos-26`, and `windows-latest`; Linux/Windows arm64 cross-builds |
| CGO | `CGO_ENABLED=0` builds compile on every listed target; CGO is not required by Nodra. The root package and `devtools` do not import MyGo, so a `CGO_ENABLED=0` Linux build that uses only them is a static executable; `bridge` and `nativeui` link MyGo, whose purego fallback makes such a build dynamically linked against glibc | Linux CI pure-Go builds; `examples/basic` must not depend on MyGo or purego and must have no `PT_INTERP` header |
| Filesystems | Local regular files for `FileStorage`; advisory locking is cooperative | persistence and conflict-detection tests |

Nodra does not promise network-filesystem locking, hard-link alias detection, or arbitrary uncoordinated writers for `CheckedFileStorage`. The public API is usable without a running MyGo application. The module requires MyGo for the `bridge` and `nativeui` integrations, but the root package and `devtools` do not import it: a program that uses only them does not link MyGo or its `init`, which locks the main goroutine to its OS thread. The redraw helpers that take a `*mygo.Window` (`Invalidate`, `InvalidateSelector`, `InvalidateSelectorWith`, `InvalidateProjection` and `InvalidateProjectionWith`) are in `nativeui`; `InvalidateTarget` is in the root package. `bridge` imports MyGo itself, so a program that uses it links MyGo and its `CGO_ENABLED=0` Linux build is not static. macOS arm64 runs native tests; the Linux/Windows arm64 build rows are compile verification only and do not promise native runtime testing.

When a supported toolchain or MyGo version changes, update this file, the compatibility policy, and CI in the same pull request. A release must not rely on an undocumented local toolchain.
