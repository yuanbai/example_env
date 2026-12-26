"""Runtime support for local publication targets."""

# rules_jvm_external publishers use short paths relative to the runfiles
# workspace. In tests and aggregate targets, inherit the caller's runfiles.
_LAUNCHER = r"""#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 0 ]]; then
    echo 'Local publishing takes no arguments' >&2
    exit 2
fi
root=${LOCAL_PUBLISH_ROOT:-${BUILD_WORKSPACE_DIRECTORY:?Use bazel run}/out}
if [[ $root != /* || $root == //* ]]; then
    echo 'LOCAL_PUBLISH_ROOT must be an absolute local directory' >&2
    exit 2
fi
export LOCAL_PUBLISH_ROOT="$root"

runfiles=${TEST_SRCDIR:-${RUNFILES_DIR:-$0.runfiles}}
RUNFILES_DIR=$(cd "$runfiles" && pwd -P)
export RUNFILES_DIR
cd "$RUNFILES_DIR"/%s
%s
"""

def shell_quote(value):
    """Quote a path as one literal argument in the generated launcher."""
    return "'" + value.replace("'", "'\\''") + "'"

def local_publish_launcher(ctx, commands, executables, files = []):
    """Run local publishing commands with their declared inputs and tools.

    Args:
      ctx: Executable rule context.
      commands: Bash commands run in the runfiles workspace with $root set.
      executables: Executable targets whose runfiles must be available.
      files: Additional files and tree artifacts needed by the commands.

    Returns:
      The executable and its merged runfiles as a list of providers.
    """
    launcher = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.write(
        output = launcher,
        content = _LAUNCHER % (shell_quote(ctx.workspace_name), commands),
        is_executable = True,
    )
    programs = [target[DefaultInfo] for target in executables]
    runfiles = ctx.runfiles(
        files = files + [program.files_to_run.executable for program in programs],
    ).merge_all([program.default_runfiles for program in programs])
    return [DefaultInfo(executable = launcher, runfiles = runfiles)]
