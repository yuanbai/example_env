"""Combine local publishers and test their outputs with independent consumers."""

load(":local_publish.bzl", "local_publish_launcher", "shell_quote")

_GO = Label("@rules_go//go:toolchain")
_JAVA = Label("@rules_java//toolchains:runtime_toolchain_type")

def _publish_all_local_impl(ctx):
    commands = [
        shell_quote("./" + publisher[DefaultInfo].files_to_run.executable.short_path)
        for publisher in ctx.attr.publishers
    ]
    return local_publish_launcher(ctx, "\n".join(commands), ctx.attr.publishers)

publish_all_local = rule(
    implementation = _publish_all_local_impl,
    executable = True,
    doc = "Run each local publisher with its own runfiles in declared order.",
    attrs = {
        "publishers": attr.label_list(mandatory = True, allow_empty = False),
    },
)

# A new repository for every test prevents an older publication from satisfying
# the consumer when an export is removed or a dependency is missing.
_TEST = r"""#!/usr/bin/env bash
set -euo pipefail
cd "$TEST_SRCDIR/$TEST_WORKSPACE"
export LOCAL_PUBLISH_ROOT="$TEST_TMPDIR/repositories"
export CONSUMER_DIR="$PWD"/%s
%s
%s
exec bash %s
"""

def _consumer_test(ctx, env, files, tool_files):
    launcher = ctx.actions.declare_file(ctx.label.name)
    exports = [
        "export %s=\"$PWD\"/%s" % (key, shell_quote(path))
        for key, path in env.items()
    ]
    ctx.actions.write(
        output = launcher,
        content = _TEST % (
            shell_quote(ctx.attr.sources.label.package),
            "\n".join(exports),
            shell_quote("./" + ctx.executable.publisher.short_path),
            shell_quote(ctx.file.verifier.short_path),
        ),
        is_executable = True,
    )
    runfiles = ctx.runfiles(
        files = [ctx.executable.publisher, ctx.file.verifier] + files,
        transitive_files = depset(transitive = [ctx.attr.sources.files, tool_files]),
    ).merge(ctx.attr.publisher[DefaultInfo].default_runfiles)
    return [DefaultInfo(executable = launcher, runfiles = runfiles)]

_TEST_ATTRS = {
    "publisher": attr.label(mandatory = True, executable = True, cfg = "target"),
    "sources": attr.label(mandatory = True),
    "verifier": attr.label(mandatory = True, allow_single_file = [".sh"]),
}

def _maven_consumer_test_impl(ctx):
    runtime = ctx.toolchains[_JAVA].java_runtime
    return _consumer_test(
        ctx,
        env = {
            "JAVA_HOME": runtime.java_home_runfiles_path,
            "MAVEN_HOME": ctx.file._maven.short_path.removesuffix("/bin/mvn"),
        },
        files = [ctx.file._maven],
        tool_files = depset(transitive = [runtime.files, ctx.attr._distribution.files]),
    )

maven_consumer_test = rule(
    implementation = _maven_consumer_test_impl,
    test = True,
    doc = "Test published artifacts with Maven and the selected Java runtime.",
    attrs = dict(
        _TEST_ATTRS,
        _distribution = attr.label(default = "//third_party/java:maven_distribution"),
        _maven = attr.label(default = "//third_party/java:maven_executable", allow_single_file = True),
    ),
    toolchains = [_JAVA],
)

def _go_consumer_test_impl(ctx):
    sdk = ctx.toolchains[_GO].sdk
    return _consumer_test(
        ctx,
        env = {
            "GOROOT": sdk.go.short_path.removesuffix("/bin/go"),
            "GO_PUBLISHER": ctx.executable._go_publisher.short_path,
            "ROOT_GO_MOD": ctx.file._go_mod.short_path,
            "ROOT_GO_SUM": ctx.file._go_sum.short_path,
        },
        files = [sdk.go, ctx.executable._go_publisher, ctx.file._go_mod, ctx.file._go_sum],
        tool_files = depset(transitive = [sdk.headers, sdk.srcs, sdk.libs, sdk.tools]),
    )

go_consumer_test = rule(
    implementation = _go_consumer_test_impl,
    test = True,
    doc = "Test published modules using the standalone Go command from the selected SDK.",
    attrs = dict(
        _TEST_ATTRS,
        _go_mod = attr.label(default = "//:go.mod", allow_single_file = True),
        _go_sum = attr.label(default = "//:go.sum", allow_single_file = True),
        _go_publisher = attr.label(
            default = "//go/com/example/tool/gomodulepublisher:gomodulepublisher_main",
            executable = True,
            cfg = "target",
        ),
    ),
    toolchains = [_GO],
)
