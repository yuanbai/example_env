# Protobuf guide

Use proto3 by default. Keep lines within 100 characters, use `snake_case`
field names and document public messages and fields. Use `optional` when
explicit presence matters and explain why above the field. Reserve removed
field names and numbers. For enums, use a wrapper message named for the type
with a nested `Enum` and `UNKNOWN = 0`.

## Package options

Match `package` and `java_package` to the path below `protobuf/` and set
`java_multiple_files = true`. Set `go_package` to the full Go import path
under `example.com/env/gen/go/`, ending in a descriptive package name such
as `greetingpb`. The corresponding Bazel import path must agree.
For a separately published module at major version 2 or higher, include
the semantic import suffix in both paths. For example, use
`example.com/env/gen/go/playground/diamond/commonpb/v2;commonpb` in
`go_package` and the path through `/v2` in `go_importpath`. The name after
the semicolon keeps the generated package name stable. See the
[local Go publishing guide](../README.md#publish-generated-go-modules-locally).

## Single-file Go package

For `greeting.proto` the [local wrapper](../tools/bazelbuild/rules_proto.bzl)
creates one neutral target and independently selectable language targets.

```python
load("//tools/bazelbuild:rules_proto.bzl", "proto_library")

proto_library(
    name = "greeting_proto",
    srcs = ["greeting.proto"],
    gen_go = True,
    gen_java = True,
    go_deps = ["//protobuf/com/example/playground/helloworld/common/proto:common_proto_go"],
    go_importpath = "example.com/env/gen/go/playground/helloworld/greetingpb",
    visibility = ["//visibility:public"],
    deps = ["//protobuf/com/example/playground/helloworld/common/proto:delivery_proto"],
)
```

Schema imports go in `deps`. Java generation follows that graph. Use
`go_deps` for imported generated Go packages. Well-known types use facades
such as `//third_party/protobuf:timestamp_proto` in schema dependencies.
The Go compiler supplies their generated bindings. Handwritten code that
imports a runtime package declares its facade directly.

## Multiple files in one Go package

Keep a separate `<stem>_proto` for each file and enable Java as needed. Leave
`gen_go` off on those targets. Declare one `go_proto_library` with all of them
in `protos` and a single matching `importpath`. List dependencies on other Go
packages in that rule's `deps`. See the
[common package](../protobuf/com/example/playground/helloworld/common/proto/BUILD.bazel)
for the complete example.

## gRPC services

Use a service schema with a documented RPC and explicit request and response
types. The [Greeter service](../protobuf/com/example/playground/helloworld/core/proto/greeter.proto)
defines its request locally and imports the existing greeting response.

```python
proto_library(
    name = "greeter_proto",
    srcs = ["greeter.proto"],
    gen_go_grpc = True,
    gen_java_grpc = True,
    go_deps = [":greeting_proto_go"],
    go_importpath = "example.com/env/gen/go/playground/helloworld/greeterpb",
    visibility = ["//visibility:public"],
    deps = [":greeting_proto"],
)
```

Both flags default to false. Enable either independently.

- `gen_java_grpc` creates `<name>_java_grpc` and implies `gen_java`. Java
  consumers declare the stub target and the message targets they use directly.
- `gen_go_grpc` implies `gen_go` and compiles the generated messages and stubs
  into the same `<name>_go` library. Set `go_importpath` to match `go_package`.
- For several files sharing a Go package, load `go_grpc_library` from
  `//tools/bazelbuild:rules_proto.bzl` to build the whole group. Use the same
  `protos`, `importpath`, and `deps` attributes as for `go_proto_library`.
  Leave both per-file Go flags off in this case.
