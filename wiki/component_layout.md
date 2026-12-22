# Component layout

Use `<root>/com/example/<category>/<component>/`. Create directories as needed.

| Root | Contents |
| --- | --- |
| `java/` | Production code and command entry points |
| `javatests/` | Tests mirroring Java packages |
| `go/` | Go packages, colocated `_test.go` files and commands |
| `protobuf/` | Schemas owned by components or subcomponents |

Choose `base` for independent foundations, `framework` for reusable frameworks,
`tool` for shared tools, `app` for application code, and `playground` for
examples. Only playground targets may depend on other playground targets.
Base components are self-contained and do not depend on other in-house components.

## Packages and targets

Give each source directory its own `BUILD.bazel`. List sources explicitly.
Name libraries after their directory, commands with a `_main` suffix, and tests
with a `_test` suffix. Use the short Bazel label when a library name matches
its directory. Limit implementation visibility to its owner and direct tests.
Expose shared APIs through public packages and put implementation details under
`internal/` when needed.

Java package names mirror their paths below the source root. Put the main
class in the library and use `java_binary` with `runtime_deps` to launch it.
Go imports use `example.com/env/` followed by the repository-relative source
directory. Keep command packages separate from importable libraries, for example
in a `cmd/` directory.

## Schema ownership

Put schemas in a flat `proto/` directory under the owning component. A complex
component can use `<subcomponent>/proto/` for local schemas and `common/proto/`
for shared ones. Match the Protobuf and Java package to the directory below
`protobuf/`. Use repository-relative imports beginning with `protobuf/com/example/`
for in-house schemas.

The [Protobuf guide](protobuf_coding_style.md) covers target declarations,
Go packages and well-known types.
