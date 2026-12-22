# Repository conventions

Read the [component layout](wiki/component_layout.md) before adding packages
and the [Protobuf guide](wiki/protobuf_coding_style.md) before changing schemas.

## Build boundaries

- Use Bazelisk, the pinned Bazel version, and Bzlmod. Declare Bazel dependencies
  in `MODULE.bazel` and Go modules in `go.mod`. Keep the generated
  `MODULE.bazel.lock`, `maven_install.json`, and `go.sum` with the source.
- Use the remote JDK 25 for Java and build tools. The Go SDK version comes from
  `go.mod`. Project languages are Java, Go, and Protobuf.
- Put external rule loads in `tools/bazelbuild/` and expose external artifacts
  through `third_party/{java,go,protobuf}/`. Other BUILD files use local labels.
  Maintain BUILD files explicitly. Gazelle provides Go dependency resolution.
- Add a dependency when a concrete target uses it. Pin stable versions, check
  the resolved graph, and keep each Protobuf generator paired with its runtime.
- Keep generated code, archives, Bazel output trees, caches, and credentials
  out of source control. Put comments on their own lines above the relevant code.

## Verification

Run the following from the root before submitting changes.

```sh
bazel run //:format
bazel build //...
bazel test //...
bazel run //java/com/example/playground/helloworld:helloworld_main
bazel run //go/com/example/playground/helloworld/cmd:helloworld_main
```

Check both examples against the output in [README.md](README.md). Format Go
sources with gofmt. For dependency changes, review `bazel mod graph --depth=1`
and the lockfile diff, then run `bazel test --lockfile_mode=error //...`.
