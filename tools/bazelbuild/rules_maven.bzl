"""Opt-in Maven publications for generated Java APIs."""

load("@rules_jvm_external//:defs.bzl", "MavenPublishInfo", "java_export", "maven_export")
load("//tools/bazelbuild:local_publish.bzl", "local_publish_launcher", "shell_quote")
load("//tools/bazelbuild:rules_java.bzl", "java_library")

def _proto_api(export):
    label = native.package_relative_label(export)
    return label.same_package_label(label.name + "_api")

def java_proto_export(name, maven_coordinates, messages, proto_deps = [], visibility = None):
    """Publish owned Java messages and depend on other message publications.

    Args:
      name: The publication target name.
      maven_coordinates: An exact group:artifact:version.
      messages: Generated Java targets owned by this artifact.
      proto_deps: Other java_proto_export labels for imported messages.
      visibility: Packages allowed to consume the export and publisher.
    """

    # The coordinate belongs on the facade over the original JavaInfo graph.
    # This lets rules_jvm_external subtract the exact imported class and source
    # jars from downstream exports, even before the owner's jars are merged.
    api = name + "_api"
    java_library(
        name = api,
        exports = messages + [_proto_api(dep) for dep in proto_deps] + ["//third_party/java:protobuf"],
        tags = ["maven_coordinates=" + maven_coordinates],
        visibility = visibility,
    )
    maven_export(
        name = name,
        lib_name = api,
        maven_coordinates = maven_coordinates,
        tags = ["no-javadocs"],
        visibility = visibility,
    )

def java_grpc_export(name, maven_coordinates, stubs, proto_export, visibility = None):
    """Export service stubs and depend on the corresponding message artifact."""
    java_export(
        name = name,
        maven_coordinates = maven_coordinates,
        exports = stubs + [
            _proto_api(proto_export),
            "//third_party/java:grpc_api",
            "//third_party/java:grpc_protobuf",
            "//third_party/java:grpc_stub",
        ],
        tags = ["no-javadocs"],
        visibility = visibility,
    )

_PUBLISHERS = attr.label_list(
    doc = "Ordered .publish targets, oldest version first within each artifact.",
    providers = [MavenPublishInfo],
    allow_empty = False,
    mandatory = True,
)

def _check_coordinates(publishers):
    seen = {}
    for publisher in publishers:
        coordinates = publisher[MavenPublishInfo].coordinates
        if coordinates in seen:
            fail("Duplicate Maven publication %s from %s and %s" % (coordinates, seen[coordinates], publisher.label))
        seen[coordinates] = publisher.label

def _maven_artifacts_impl(ctx):
    _check_coordinates(ctx.attr.publishers)
    files = []
    for publisher in ctx.attr.publishers:
        info = publisher[MavenPublishInfo]
        files.extend([info.pom, info.artifact])
        files.extend(info.classifier_artifacts.values())
    return [DefaultInfo(files = depset(files))]

maven_artifacts = rule(
    implementation = _maven_artifacts_impl,
    doc = "Build the POM, binary JAR and classifier JARs for each publication.",
    attrs = {"publishers": _PUBLISHERS},
)

_LOCAL_REPOSITORY = r"""
export JAVA_RUNFILES="$RUNFILES_DIR"
export GPG_SIGN=false USE_IN_MEMORY_PGP_KEYS=false
unset MAVEN_USER MAVEN_PASSWORD PGP_SIGNING_KEY PGP_SIGNING_PWD

repo="$root/maven-repo"
mkdir -p "$repo"
path=${repo//%/%25}
path=${path//#/%23}
path=${path//\?/%3F}
export MAVEN_REPO="file://${path// /%20}"
"""

def _maven_publish_local_impl(ctx):
    publishers = ctx.attr.publishers
    _check_coordinates(publishers)

    # Each publisher rewrites the artifact's shared maven-metadata.xml.
    # Preserve the declared order so the final version remains the latest.
    commands = [_LOCAL_REPOSITORY]
    for publisher in publishers:
        executable = publisher[DefaultInfo].files_to_run.executable
        commands.append(shell_quote("./" + executable.short_path))
    commands.append('echo "Local Maven repository: $MAVEN_REPO"')
    return local_publish_launcher(ctx, "\n".join(commands), publishers)

maven_publish_local = rule(
    implementation = _maven_publish_local_impl,
    doc = "Run the selected Maven publishers sequentially against a local file repository.",
    executable = True,
    attrs = {"publishers": _PUBLISHERS},
)
