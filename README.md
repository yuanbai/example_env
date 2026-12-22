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

## Publish Java libraries locally

The [component BUILD file](protobuf/com/example/playground/helloworld/BUILD.bazel)
opts into two Java 25 Maven artifacts. The versions are independent of the
Bazel module version. Both artifacts for this component share `_VERSION`.

| Coordinate | Contents and compile dependencies |
| --- | --- |
| `com.example:helloworld-proto:0.1.0` | Messages from all four schemas, with `protobuf-java` 4.37.1 |
| `com.example:helloworld-grpc:0.1.0` | Service stubs, with the matching message artifact and gRPC API, Protobuf and stub libraries 1.86.0 |

Run either command from the checkout root. The second also verifies consumption.

```sh
tools/maven/publish_local.sh
tools/maven/publish_local.sh --verify
```

The script checks the greeting JARs and POMs, then publishes both artifacts
and the diamond fixtures below with checksums under `out/maven-repo/com/example/`. It sets
the destination to a local file URL even if `MAVEN_REPO` is already set.
Publishing the same version again replaces its local files. Normal Bazel
builds and tests do not publish anything.

`--verify` copies the [independent Maven consumer](examples/maven-consumer)
to a temporary directory and runs `clean verify` with a fresh dependency
cache. It uses Bazel's remote JDK 25 and downloads Apache Maven 3.10.3
with a pinned SHA-512 checksum. This requires Bash, curl, shasum, tar and
network access for Maven Central. The message module checks serialization
without gRPC. The gRPC module resolves the messages transitively and tests
unary and all three streaming modes over loopback with a test-only transport.

With a separate Maven installation and JDK 25, you can run the consumer
directly after publishing. Pass the file repository URL printed by the
script. A fresh Maven cache avoids stale copies of a republished version.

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

`tools/maven/publish_local.sh --verify` runs the entire matrix in a
temporary copy with a new Maven cache. Each negative case must fail for
the expected reason. To run the mixed-version case with B first after
publishing, use JDK 25 and Maven from the checkout root.

```sh
mvn -f examples/maven-consumer/pom.xml -pl diamond -Pb-first \
    -Dexample.repo.url="file://$PWD/out/maven-repo" \
    -Dmaven.repo.local="$(mktemp -d)" clean verify
```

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
| Go module resolution | Gazelle 0.55.0, with hand-maintained BUILD files |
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
