# example_env

Bazel builds Java and Go message libraries and gRPC stubs from shared Protobuf schemas. The
[playground](protobuf/com/example/playground/helloworld/core/proto/BUILD.bazel)
includes a single-file Go package, a package spanning two schemas, a cross-package
import, a well-known type, and a gRPC service with unary and streaming methods.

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
bazel run //java/com/example/playground/helloworld:helloworld_main
bazel run //go/com/example/playground/helloworld/cmd:helloworld_main
```

Both examples print `Hello, example_env!`. The format target reports
Buildifier diffs and lint warnings without editing files. The tests exercise
Go serialization and a Java → Go → Java exchange over standard input and
output. Each side validates an independently constructed message, including
the recipient, Unicode text, and nanosecond timestamp.

## Build a schema for both languages

For the [greeting schema](protobuf/com/example/playground/helloworld/core/proto/greeting.proto),
the local macro produces three targets in the same Bazel package.

| Target | Consumer |
| --- | --- |
| `greeting_proto` | Other schemas importing this file |
| `greeting_proto_java` | Java code using `com.example.playground.helloworld.core.proto.Greeting` |
| `greeting_proto_go` | Go code importing `example.com/env/gen/go/playground/helloworld/greetingpb` |

```sh
bazel build //protobuf/com/example/playground/helloworld/core/proto:greeting_proto_java \
            //protobuf/com/example/playground/helloworld/core/proto:greeting_proto_go
```

The build produces a Java library and a Go archive. Consumers depend directly on
the Bazel targets. See the [Java consumer](java/com/example/playground/helloworld/BUILD.bazel)
and [Go consumer](go/com/example/playground/helloworld/BUILD.bazel).

For a new schema, follow the [component layout](wiki/component_layout.md) and
[Protobuf guide](wiki/protobuf_coding_style.md). Generated packages live in
Bazel outputs. Use `bazel test` for the examples. Standalone `go test ./...`
and `go mod tidy` cannot resolve these generated imports from the source tree.

## Generate gRPC clients and servers

Use `gen_java_grpc = True` or `gen_go_grpc = True` on a local
`proto_library` to generate that language's messages and service stubs.
The [Greeter example](protobuf/com/example/playground/helloworld/core/proto/BUILD.bazel)
enables both. Java exposes `greeter_proto_java` for messages and
`greeter_proto_java_grpc` for services. Go includes both in `greeter_proto_go`
so there is one library per import path.

```sh
bazel build //protobuf/com/example/playground/helloworld/core/proto:greeter_proto_java_grpc \
            //protobuf/com/example/playground/helloworld/core/proto:greeter_proto_go
bazel test //javatests/com/example/playground/helloworld:grpc_interop_test \
           //go/com/example/playground/helloworld:grpc_interop_test
```

Each test starts its own server on an ephemeral loopback port and exercises
all four `Greeter` methods with the other language's generated client.

- The [Java server test](javatests/com/example/playground/helloworld/GrpcInteropTest.java)
  runs the [Go client](go/com/example/playground/helloworld/grpcclient/main.go).
- The [Go server test](go/com/example/playground/helloworld/grpc_interop_test.go)
  runs the [Java client](javatests/com/example/playground/helloworld/GrpcClient.java).

| RPC | Mode | What each client verifies |
| --- | --- | --- |
| `SayHello` | Unary | One complete greeting for one request |
| `ListGreetings` | Server streaming | One ordered reply per batch entry followed by a clean stream end |
| `CollectGreetings` | Client streaming | A single ordered batch after the client closes its send side |
| `ExchangeGreetings` | Bidirectional streaming | Each reply arrives before the client sends the next request or closes its send side |

Each streaming method runs with repeated and Unicode names and again with
empty input. Both clients compare complete messages, including the nested
recipient and nanosecond timestamp. No running service is required.

## Build, verify and publish locally

Run from the checkout root. These commands build the artifacts, test them
from independent projects, then publish to the ignored `out/` directory.

```sh
bazel build //:artifacts
bazel test //:artifact_tests
bazel run //:publish_local
```

| Scope | Build | Verify | Publish locally |
| --- | --- | --- | --- |
| Both | `//:artifacts` | `//:artifact_tests` | `//:publish_local` |
| Maven | `//:maven_artifacts` | `//:maven_consumer_tests` | `//:publish_maven_local` |
| Go | `//:go_modules` | `//:go_consumer_tests` | `//:publish_go_local` |

The [release targets](protobuf/com/example/playground/BUILD.bazel) declare
the publications once. Bazel supplies the files and tools to the publishers
and [consumer tests](tools/bazelbuild/rules_artifacts.bzl) through runfiles.
The combined build currently produces nine Maven releases and ten Go module
releases, including the diamond fixtures.

Tests use the same publishers as `bazel run`, each with an empty repository
under `TEST_TMPDIR`. They leave `out/` untouched. The independent consumers
use native Maven and Go resolution with their own scratch caches. Bazel
supplies JDK 25, the Go SDK and Apache Maven. The tests need Bash, loopback
networking and access to Maven Central and the Go public module proxy.
`bazel test //...` includes these tests. For a quick check that skips the
network-dependent consumers, use `bazel test --test_tag_filters=-requires-network //...`.

Publishing is a separate, explicit step. Use
`bazel test //:artifact_tests && bazel run //:publish_local` to publish only
after verification succeeds. The combined publisher runs Go first, then
Maven. Each publisher writes to a local filesystem directory. Neither
requires registry credentials.

## Publish Java libraries locally

The [component BUILD file](protobuf/com/example/playground/helloworld/BUILD.bazel)
opts into two Java 25 Maven artifacts. The versions are independent of the
Bazel module version. Both artifacts for this component share `_VERSION`.

| Coordinate | Contents and compile dependencies |
| --- | --- |
| `com.example:helloworld-proto:0.1.0` | Messages from all four schemas, with `protobuf-java` 4.37.1 |
| `com.example:helloworld-grpc:0.1.0` | Service stubs, with the matching message artifact and gRPC API, Protobuf and stub libraries 1.86.0 |

```sh
bazel build //:maven_artifacts
bazel test //:maven_consumer_tests
bazel run //:publish_maven_local
```

The Maven rule collects each POM, JAR and sources JAR from the corresponding
`.publish` target. It publishes releases sequentially, oldest first for each
artifact, to preserve shared version metadata. The publisher overrides
`MAVEN_REPO` with a file URL, disables signing and writes artifacts and
checksums under `out/maven-repo/com/example/`. Publishing an existing Maven
version replaces its local files.

The suite checks the greeting JARs and POMs, then runs `clean verify` in
a temporary copy of the [independent Maven consumer](examples/maven-consumer).
The message module checks serialization without gRPC. The gRPC module
resolves the messages transitively and tests
unary and all three streaming modes over loopback with a test-only transport.

With a separate Maven installation and JDK 25, you can run the consumer
directly after publishing. Pass the file repository URL printed by the
publisher. A fresh Maven cache avoids stale copies of a republished version.

```sh
mvn -f examples/maven-consumer/pom.xml \
    -Dexample.repo.url="file://$PWD/out/maven-repo" \
    -Dmaven.repo.local="$(mktemp -d)" clean verify
```

These commands build and check the packages without publishing.

```sh
bazel build //protobuf/com/example/playground/helloworld:all
bazel test //javatests/com/example/playground/helloworld:maven_artifacts_test
```

The [local export macros](tools/bazelbuild/rules_maven.bzl) use
`rules_jvm_external`. Keep the runtime coordinates in `third_party/java` aligned
with the Bazel modules. When changing the component version, update
`helloworld.version` in the standalone consumer or pass it on the Maven
command line. Javadoc and raw schema archives are omitted.

### Shared Protobuf dependencies

Publish a shared schema once. Declare its schema label in the importing
`proto_library`'s `deps` and its publication label in `java_proto_export`'s
`proto_deps`. Only list the importing component's own Java targets in
`messages`. See [A's BUILD file](protobuf/com/example/playground/diamond/a/proto/BUILD.bazel).
The shared classes and sources stay in their own JARs. Each importing POM
declares the exact shared version it compiled against at compile scope.

The [standalone Maven application](examples/maven-consumer/diamond/pom.xml)
depends directly on A and B. It pins the highest requested release of C
in `dependencyManagement`, assuming backwards compatibility within one
major version. This is an explicit application pin. Maven Enforcer rejects
downgrades and limits this application to C 1.x. The integration tests
compare the pin with the original published POMs, inspect the binary and
sources JARs, and check the actual classpath for one copy of C.

The [fixture directories](protobuf/com/example/playground/diamond) represent
separate releases of C and their corresponding B releases. They preserve
the same logical schema paths and Java packages. A 1.4.0 always uses C 1.2.0.
C 1.5.0 adds a field that the test round-trips through both generated APIs.
The incompatible 2.0.0 release is a negative test fixture.

| B release | C requested by B | C selected by application | Expected result |
| --- | --- | --- | --- |
| 2.2.0 | 1.2.0 | 1.2.0 | Matching versions pass |
| 2.3.0 | 1.5.0 | 1.5.0 | Both dependency orders pass |
| 2.3.0 | 1.5.0 | 1.2.0 | Downgrade rejected |
| 2.2.0 | 1.2.0 | 1.5.0 | Unrequested upgrade rejected |
| 3.0.0 | 2.0.0 | 1.5.0 or 2.0.0 | Mixed majors rejected |

`bazel test //:maven_consumer_tests` runs the entire matrix in a
temporary copy with a new Maven cache. Each negative case must fail for
the expected reason. To run the mixed-version case with B first after
publishing, use JDK 25 and Maven from the checkout root.

```sh
mvn -f examples/maven-consumer/pom.xml -pl diamond -Pb-first \
    -Dexample.repo.url="file://$PWD/out/maven-repo" \
    -Dmaven.repo.local="$(mktemp -d)" clean verify
```

## Publish generated Go modules locally

Each generated Go package owns one module. The module path matches its existing
Go import path. The [Hello World exports](protobuf/com/example/playground/helloworld/BUILD.bazel)
use the prefix `example.com/env/gen/go/playground/helloworld/` and version `v0.1.0`.

| Module | Generated sources | Direct dependencies |
| --- | --- | --- |
| `commonpb` | Person and Delivery | Protobuf |
| `greetingpb` | Greeting | commonpb and Protobuf |
| `greeterpb` | Request and batch messages, Greeter client and server | greetingpb, Protobuf and gRPC |

```sh
bazel build //:go_modules
bazel test //:go_consumer_tests
bazel run //:publish_go_local
```

The [export rule](tools/bazelbuild/rules_go_module.bzl) takes a generated Go
library, a stable version and the direct exports in `module_deps`. Each dependency
must match the exact Go library used by the generator. Bazel compiles each
release snapshot before packaging it. The
[packager](go/com/example/tool/gomodulepublisher) takes runtime pins and the Go
version from the root `go.mod`. Each ZIP contains only that package's generated
sources and its own `go.mod`. Add top-level exports to the
[release group](protobuf/com/example/playground/BUILD.bazel) to include their
transitive releases in the local proxy.

The publisher writes `@v/list`, `.info`, `.mod` and `.zip` files under the ignored
`out/go-proxy/` directory. It checks all releases for version conflicts under
one lock before installing any files. Identical releases can be published
again. If the archive or manifest changes, bump the version and update dependent releases
and consumer checksums. Commit the consumer manifests and sums. Keep generated
sources, archives and proxy data out of Git.

### Verify independent Go consumers

`bazel test //:go_consumer_tests` uses Bazel's Go SDK to seed an empty test
cache with only the pinned public runtimes. It then runs the
[standalone modules](examples/go-consumer) outside the checkout with
`GOWORK=off`, no replacements and only the staged file proxy. It verifies
module checksums, round-trips a nested
message without gRPC, and exercises unary, server-streaming, client-streaming
and bidirectional calls over loopback.

With Go 1.27.5 installed, run the samples directly after publishing. The
first download fills your cache with the public dependencies. The subshell
keeps the local settings scoped to this run.

```sh
(
    set -e
    export GOWORK=off GOTOOLCHAIN=local
    go mod download
    export GOPROXY="file://$PWD/out/go-proxy"
    export GONOPROXY=none GONOSUMDB=example.com/env/gen/go
    for project in messages grpc diamond; do
        (cd "examples/go-consumer/$project" && go test -mod=readonly -count=1 ./...)
    done
)
```

### Go diamond dependency

The [diamond consumer](examples/go-consumer/diamond) imports A and B. A
`v1.4.0` requires C `v1.2.0`. Each verification case starts without a requirement
on C. Go's minimal version selection picks the highest version requested for
the same module path and records it as indirect. This relies on backward
compatibility within the major version. The test passes the same generated
Common between A and B and round-trips the field added in C `v1.5.0`.

| Go B release | C required by B | Verified result |
| --- | --- | --- |
| `v1.7.0` | `v1.2.0` | C stays at `v1.2.0` even with a newer version available |
| `v1.8.0` | `v1.5.0` | C resolves to `v1.5.0` in both dependency orders |
| `bpb/v2` at `v2.0.0` | `commonpb/v2` at `v2.0.0` | The verifier rejects mixed C majors before linking |

The Go fixtures use their own B versions so compatible releases share one
import path. Go permits separate `/v2` modules to coexist with v1. These
fixtures retain identical Protobuf descriptor names, so the verifier uses
the publisher's `check` command on the selected generated module paths.
Applications combining independently published releases need the same
check if they reuse descriptor names across major versions.

## Toolchains and dependencies

| Component | Selection |
| --- | --- |
| Bazel | 9.4.0 via `.bazelversion` |
| Java | Remote JDK 25 LTS for compilation, execution and tools via `rules_java` 10.0.0 |
| Go | 1.27.5 from `go.mod` via `rules_go` 0.66.0 |
| Protobuf | 37.1 with its Java runtime 4.37.1 |
| Go Protobuf | `google.golang.org/protobuf` v1.36.12 supplies both generator and runtime |
| gRPC Java | 1.86.0 for the compiler plugin, runtime, and Netty transport |
| gRPC Go | `google.golang.org/grpc` v1.86.0 with `protoc-gen-go-grpc` v1.6.2 |
| Maven resolution | `rules_jvm_external` 7.3 with `maven_install.json` |
| Independent Maven tests | Apache Maven 3.10.3 pinned by SHA-512 in `MODULE.bazel` |
| Go module resolution | Gazelle 0.55.0, with hand-maintained BUILD files |
| Go module packaging | `golang.org/x/mod` v0.44.0 for manifests, versions and ZIPs |
| Bazel formatting | `buildifier_prebuilt` 10.3.0.2 |
| macOS toolchain | `apple_support` 2.14.0 for compatibility with `rules_cc` 0.2.31 |

To change a Go dependency, update its exact version in `go.mod`, then run
`bazel run @rules_go//go -- mod download <module-path>`. Expose new direct
repositories through `go_deps` in `MODULE.bazel` and add only the packages
needed under `third_party/go`.

The gRPC Java module uses a checksum-pinned release archive until the Bazel
Central Registry carries 1.86.0. Protobuf and gRPC Java share a Maven repository.
After updating either module, run `REPIN=1 bazel run @unpinned_maven//:pin` and
review `maven_install.json`. Keep the Protobuf Java runtime supplied by the
Protobuf module.

After dependency changes, run `bazel mod tidy`, build and test, and review
`MODULE.bazel.lock` and `go.sum` with the manifests. Verify reproducibility
with `bazel test --lockfile_mode=error //...`.

See [AGENTS.md](AGENTS.md) for contribution and verification rules.
