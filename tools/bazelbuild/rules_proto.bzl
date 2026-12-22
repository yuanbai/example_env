"""Generate Java and Go message libraries and optional gRPC stubs."""

load("@grpc-java//:java_grpc_library.bzl", _java_grpc_library = "java_grpc_library")
load("@protobuf//bazel:java_proto_library.bzl", _java_proto_library = "java_proto_library")
load("@protobuf//bazel:proto_library.bzl", _proto_library = "proto_library")
load(
    "@rules_go//proto:def.bzl",
    _go_grpc_library = "go_grpc_library",
    _go_proto_library = "go_proto_library",
)

# Use one of these rules when several files share a Go import path.
go_grpc_library = _go_grpc_library
go_proto_library = _go_proto_library

def proto_library(
        name,
        srcs,
        deps = [],
        gen_java = False,
        gen_go = False,
        go_importpath = None,
        go_deps = [],
        visibility = None,
        testonly = None,
        gen_java_grpc = False,
        gen_go_grpc = False,
        import_prefix = "",
        strip_import_prefix = None):
    """Declare one schema and optionally generate its Java and Go libraries.

    Args:
      name: Schema file stem followed by _proto.
      srcs: The corresponding .proto file.
      deps: Schema targets for imported files.
      gen_java: Create <name>_java.
      gen_go: Create <name>_go for a single-file Go package.
      go_importpath: Full go_package import path, required for Go generation.
      go_deps: Generated Go libraries for imported packages.
      visibility: Access to the schema and generated libraries.
      testonly: Restrict all targets to test consumers.
      gen_java_grpc: Generate <name>_java_grpc and its <name>_java messages.
      gen_go_grpc: Generate messages and gRPC stubs together in <name>_go.
      import_prefix: Prefix for the logical schema path exposed to importers.
      strip_import_prefix: Physical path prefix to remove before adding import_prefix.
    """
    if not name.endswith("_proto") or srcs != [name.removesuffix("_proto") + ".proto"]:
        fail("Each <stem>_proto target must declare only <stem>.proto in srcs")
    generate_go = gen_go or gen_go_grpc
    if generate_go and not go_importpath:
        fail("Go generation requires go_importpath matching the schema's go_package")
    if not generate_go and (go_importpath or go_deps):
        fail("go_importpath and go_deps require gen_go or gen_go_grpc")

    _proto_library(
        name = name,
        srcs = srcs,
        import_prefix = import_prefix,
        strip_import_prefix = strip_import_prefix,
        deps = deps,
        testonly = testonly,
        visibility = visibility,
    )

    if gen_java or gen_java_grpc:
        _java_proto_library(
            name = name + "_java",
            deps = [":" + name],
            testonly = testonly,
            visibility = visibility,
        )

    if gen_java_grpc:
        _java_grpc_library(
            name = name + "_java_grpc",
            srcs = [":" + name],
            deps = [":" + name + "_java"],
            testonly = testonly,
            visibility = visibility,
        )

    if generate_go:
        go_rule = _go_grpc_library if gen_go_grpc else _go_proto_library
        go_rule(
            name = name + "_go",
            protos = [":" + name],
            importpath = go_importpath,
            deps = go_deps,
            testonly = testonly,
            visibility = visibility,
        )
