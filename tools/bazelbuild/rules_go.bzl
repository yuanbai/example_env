"""Repository entry points for Go targets."""

load(
    "@rules_go//go:def.bzl",
    _go_binary = "go_binary",
    _go_library = "go_library",
    _go_test = "go_test",
)

go_binary = _go_binary
go_library = _go_library
go_test = _go_test
