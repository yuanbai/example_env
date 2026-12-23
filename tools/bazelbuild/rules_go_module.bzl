"""Build a source module from one generated Go package, without publishing it."""

load("@rules_go//go:def.bzl", "GoInfo")

_GoModuleInfo = provider(
    "A module release directory and the exact Go library it packages.",
    fields = ["release", "library"],
)

def _go_module_export_impl(ctx):
    library = ctx.attr.library
    srcs = library[OutputGroupInfo].go_generated_srcs
    release = ctx.actions.declare_directory(ctx.label.name)
    args = ctx.actions.args()
    args.add("pack")
    args.add("-path", library[GoInfo].importpath)
    args.add("-version", ctx.attr.version)
    args.add("-root", ctx.file._root_mod)
    args.add("-out", release.path)
    deps = []

    # Snapshots may have identical import paths. Match the exact Bazel target.
    libraries = [dep.data.label for dep in library[GoInfo].deps]
    for dep in ctx.attr.module_deps:
        shared = dep[_GoModuleInfo]
        if shared.library not in libraries:
            fail("%s does not depend on %s" % (library.label, shared.library))
        args.add("-dep", shared.release.path)
        deps.append(shared.release)
    args.add_all(srcs)
    ctx.actions.run(
        executable = ctx.executable._publisher,
        arguments = [args],
        inputs = depset([ctx.file._root_mod] + deps, transitive = [srcs]),
        outputs = [release],
        mnemonic = "GoModuleZip",
    )
    return [
        DefaultInfo(files = depset(
            [release],
            transitive = [dep[DefaultInfo].files for dep in ctx.attr.module_deps],
        )),
        _GoModuleInfo(release = release, library = library.label),
    ]

go_module_export = rule(
    implementation = _go_module_export_impl,
    doc = "Build a versioned module from a go_proto_library or go_grpc_library.",
    attrs = {
        "library": attr.label(mandatory = True, providers = [GoInfo]),
        "version": attr.string(mandatory = True),
        "module_deps": attr.label_list(providers = [_GoModuleInfo]),
        "_root_mod": attr.label(default = "//:go.mod", allow_single_file = True),
        "_publisher": attr.label(
            default = "//go/com/example/tool/gomodulepublisher:gomodulepublisher_main",
            cfg = "exec",
            executable = True,
        ),
    },
)
