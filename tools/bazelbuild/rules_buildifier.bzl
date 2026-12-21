"""Local entry point for checking BUILD and Starlark files."""

load("@buildifier_prebuilt//:rules.bzl", _buildifier = "buildifier")

buildifier = _buildifier
