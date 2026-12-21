"""Repository entry points for Java targets."""

load(
    "@rules_java//java:defs.bzl",
    _java_binary = "java_binary",
    _java_library = "java_library",
    _java_test = "java_test",
)

java_binary = _java_binary
java_library = _java_library
java_test = _java_test
