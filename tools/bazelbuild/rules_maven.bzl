"""Opt-in Maven publications for generated Java APIs."""

load("@rules_jvm_external//:defs.bzl", "java_export", "maven_export")
load("//tools/bazelbuild:rules_java.bzl", "java_library")

def _proto_api(export):
    label = native.package_relative_label(export)
    return label.same_package_label(label.name + "_api")

def java_proto_export(name, maven_coordinates, messages, proto_deps = []):
    """Publish owned Java messages and depend on other message publications.

    Args:
      name: The publication target name.
      maven_coordinates: An exact group:artifact:version.
      messages: Generated Java targets owned by this artifact.
      proto_deps: Other java_proto_export labels for imported messages.
    """

    # The coordinate belongs on the facade over the original JavaInfo graph.
    # This lets rules_jvm_external subtract the exact imported class and source
    # jars from downstream exports, even before the owner's jars are merged.
    api = name + "_api"
    java_library(
        name = api,
        exports = messages + [_proto_api(dep) for dep in proto_deps] + ["//third_party/java:protobuf"],
        tags = ["maven_coordinates=" + maven_coordinates],
    )
    maven_export(
        name = name,
        lib_name = api,
        maven_coordinates = maven_coordinates,
        tags = ["no-javadocs"],
    )

def java_grpc_export(name, maven_coordinates, stubs, proto_export):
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
    )
