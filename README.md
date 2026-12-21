# blancos_env

Bazel builds Java and Go libraries from the same Protobuf schemas. The
[playground](protobuf/dev/blancos/playground/helloworld/core/proto/BUILD.bazel)
includes a single-file Go package, a package spanning two schemas, a cross-package
import, and a well-known type.

## Quick start

Install [Bazelisk](https://github.com/bazelbuild/bazelisk) as `bazel` (tested
with 1.31.0). On macOS, install the Xcode command line tools as well. The first
build needs network access to fetch Bazel, the remote JDK, Go SDK, Protobuf
compiler, and dependencies. Bazel manages the language toolchains.

Run from the repository root.

```sh
bazel version
bazel run //:format
bazel build //...
bazel test //...
bazel run //java/dev/blancos/playground/helloworld:helloworld_main
bazel run //go/dev/blancos/playground/helloworld/cmd:helloworld_main
```

Both examples print `Hello, blancos_env!`. The format target reports
Buildifier diffs and lint warnings without editing files. The tests exercise
Go serialization and a Java → Go → Java exchange over standard input and
output. Each side validates an independently constructed message, including
the recipient, Unicode text, and nanosecond timestamp.

## Build a schema for both languages

For the [greeting schema](protobuf/dev/blancos/playground/helloworld/core/proto/greeting.proto),
the local macro produces three targets in the same Bazel package.

| Target | Consumer |
| --- | --- |
| `greeting_proto` | Other schemas importing this file |
| `greeting_proto_java` | Java code using `dev.blancos.playground.helloworld.core.proto.Greeting` |
| `greeting_proto_go` | Go code importing `blancos.dev/env/gen/go/playground/helloworld/greetingpb` |

```sh
bazel build //protobuf/dev/blancos/playground/helloworld/core/proto:greeting_proto_java \
            //protobuf/dev/blancos/playground/helloworld/core/proto:greeting_proto_go
```

The build produces a Java library and a Go archive. Consumers depend directly on
the Bazel targets. See the [Java consumer](java/dev/blancos/playground/helloworld/BUILD.bazel)
and [Go consumer](go/dev/blancos/playground/helloworld/BUILD.bazel).

For a new schema, follow the [component layout](wiki/component_layout.md) and
[Protobuf guide](wiki/protobuf_coding_style.md). Generated packages live in
Bazel outputs. Use `bazel test` for the examples. Standalone `go test ./...`
and `go mod tidy` cannot resolve these generated imports from the source tree.

## Toolchains and dependencies

| Component | Selection |
| --- | --- |
| Bazel | 9.4.0 via `.bazelversion` |
| Java | Remote JDK 25 LTS for compilation, execution and tools via `rules_java` 10.0.0 |
| Go | 1.27.5 from `go.mod` via `rules_go` 0.66.0 |
| Protobuf | 37.1 with its Java runtime 4.37.1 |
| Go Protobuf | `google.golang.org/protobuf` v1.36.12 supplies both generator and runtime |
| Go module resolution | Gazelle 0.55.0, with hand-maintained BUILD files |
| Bazel formatting | `buildifier_prebuilt` 10.3.0.2 |
| macOS toolchain | `apple_support` 2.14.0 for compatibility with `rules_cc` 0.2.31 |

To change a Go dependency, update its exact version in `go.mod`, then run
`bazel run @rules_go//go -- mod download <module-path>`. Expose new direct
repositories through `go_deps` in `MODULE.bazel` and add only the packages
needed under `third_party/go`. The Java runtime is exported straight from the
Protobuf module. No project Maven catalog is needed for this setup.

After dependency changes, run `bazel mod tidy`, build and test, and review
`MODULE.bazel.lock` and `go.sum` with the manifests. Verify reproducibility
with `bazel test --lockfile_mode=error //...`.

See [AGENTS.md](AGENTS.md) for contribution and verification rules.
