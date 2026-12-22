"""Repository entry points for Java targets."""

load("@protobuf//:protobuf_version.bzl", _PROTOBUF_JAVA_VERSION = "PROTOBUF_JAVA_VERSION")
load(
    "@rules_java//java:defs.bzl",
    _java_binary = "java_binary",
    _java_library = "java_library",
    _java_test = "java_test",
)

PROTOBUF_JAVA_VERSION = _PROTOBUF_JAVA_VERSION
java_binary = _java_binary
java_library = _java_library
java_test = _java_test
