# Protobuf guide

Use proto3 by default. Keep lines within 100 characters, use `snake_case`
field names and document public messages and fields. Use `optional` when
explicit presence matters and explain why above the field. Reserve removed
field names and numbers. For enums, use a wrapper message named for the type
with a nested `Enum` and `UNKNOWN = 0`.

## Package options

Match `package` and `java_package` to the path below `protobuf/` and set
`java_multiple_files = true`. Set `go_package` to the full Go import path
under `blancos.dev/env/gen/go/`, ending in a descriptive package name such
as `greetingpb`. The corresponding Bazel import path must agree.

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
    go_deps = ["//protobuf/dev/blancos/playground/helloworld/common/proto:common_proto_go"],
    go_importpath = "blancos.dev/env/gen/go/playground/helloworld/greetingpb",
    visibility = ["//visibility:public"],
    deps = ["//protobuf/dev/blancos/playground/helloworld/common/proto:delivery_proto"],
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
[common package](../protobuf/dev/blancos/playground/helloworld/common/proto/BUILD.bazel)
for the complete example.
