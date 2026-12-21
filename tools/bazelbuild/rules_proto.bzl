"""Generate Java and Go libraries from the same schema targets."""

load("@protobuf//bazel:java_proto_library.bzl", _java_proto_library = "java_proto_library")
load("@protobuf//bazel:proto_library.bzl", _proto_library = "proto_library")
load("@rules_go//proto:def.bzl", _go_proto_library = "go_proto_library")

# Use this form when several files belong to the same Go import path.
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
        testonly = None):
    """Declare one schema and optionally generate its Java and Go libraries.

    Args:
      name: Schema file stem followed by _proto.
      srcs: The corresponding .proto file.
      deps: Schema targets for imported files.
      gen_java: Create <name>_java.
      gen_go: Create <name>_go for a single-file Go package.
      go_importpath: Full go_package import path, required with gen_go.
      go_deps: Generated Go libraries for imported packages.
      visibility: Access to the schema and generated libraries.
      testonly: Restrict all targets to test consumers.
    """
    if not name.endswith("_proto") or srcs != [name.removesuffix("_proto") + ".proto"]:
        fail("Each <stem>_proto target must declare only <stem>.proto in srcs")
    if gen_go and not go_importpath:
        fail("gen_go requires go_importpath matching the schema's go_package")
    if not gen_go and (go_importpath or go_deps):
        fail("go_importpath and go_deps require gen_go")

    _proto_library(
        name = name,
        srcs = srcs,
        deps = deps,
        testonly = testonly,
        visibility = visibility,
    )

    if gen_java:
        _java_proto_library(
            name = name + "_java",
            deps = [":" + name],
            testonly = testonly,
            visibility = visibility,
        )

    if gen_go:
        _go_proto_library(
            name = name + "_go",
            protos = [":" + name],
            importpath = go_importpath,
            deps = go_deps,
            testonly = testonly,
            visibility = visibility,
        )
