#!/usr/bin/env bash
# Publish exclusively to the ignored file proxy in this checkout.
set -euo pipefail

if [[ $# -gt 1 || ( $# -eq 1 && $1 != --verify ) ]]; then
    echo "Usage: $0 [--verify]" >&2
    exit 2
fi

cd "$(dirname "$0")/../.."
repo="$(pwd -P)/out/go-proxy"
bundle=//protobuf/com/example/playground:go_modules
tool=//go/com/example/tool/gomodulepublisher:gomodulepublisher_main
bazel build --lockfile_mode=error "$bundle" "$tool"
exec_root=$(bazel info execution_root)
outputs() {
    bazel cquery --lockfile_mode=error --noshow_progress --output=files "config($1, target)"
}
publisher="$exec_root/$(outputs "$tool")"
paths=$(outputs "$bundle")
releases=()
while IFS= read -r path; do
    releases+=("$exec_root/$path")
done <<< "$paths"
"$publisher" publish "$repo" "${releases[@]}"

file_url() {
    local path=${1//%/%25}
    path=${path//#/%23}
    path=${path//\?/%3F}
    path=${path//,/%2C}
    path=${path//|/%7C}
    printf 'file://%s' "${path// /%20}"
}
proxy=$(file_url "$repo")
echo "Local Go proxy: $proxy"
if [[ $# -eq 0 ]]; then
    exit 0
fi

# Cache only pinned public dependencies before isolating the consumers.
goroot=$(bazel run --lockfile_mode=error --noshow_progress @rules_go//go -- env GOROOT)
go="$goroot/bin/go"
work=$(mktemp -d "${TMPDIR:-/tmp}/example-go.XXXXXXXX")
trap 'chmod -R u+w "$work" && rm -rf -- "$work"' EXIT
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOPRIVATE= GONOPROXY=none
export GOROOT="$goroot"
export GONOSUMDB=example.com/env/gen/go GOSUMDB=sum.golang.org
mkdir "$work/public"
cp go.mod go.sum "$work/public/"
(
    cd "$work/public"
    "$go" mod edit -droprequire=golang.org/x/mod -droprequire=google.golang.org/grpc/cmd/protoc-gen-go-grpc
    GOPROXY=https://proxy.golang.org GOMODCACHE="$work/public-cache" "$go" mod download
)

# No public proxy or VCS fallback for generated modules, even on a cache miss.
export GOPROXY="$proxy,$(file_url "$work/public-cache/cache/download")"
export GOMODCACHE="$work/cache"
cp -R examples/go-consumer "$work/consumer"
for project in messages grpc diamond; do
    (
        cd "$work/consumer/$project"
        if grep -E '^[[:space:]]*replace[[:space:]]' go.mod; then
            echo "Consumer must resolve published versions without replacements" >&2
            exit 1
        fi
        "$go" test -mod=readonly -count=1 -v ./...
        "$go" mod verify
        if [[ $project == messages ]]; then
            "$go" list -deps -test ./... > "$work/packages"
            if grep -E '^google\.golang\.org/grpc(/|$)|/greeterpb$' "$work/packages"; then
                echo "Unexpected gRPC dependency in message consumer" >&2
                exit 1
            fi
        fi
    )
    cmp "examples/go-consumer/$project/go.sum" "$work/consumer/$project/go.sum"
done

# Recreate the graph from A and B alone for each case. A previous run's
# indirect requirement on C would otherwise mask minimum version selection.
cd "$work/consumer/diamond"
diamond=example.com/env/gen/go/playground/diamond
a="$diamond/apb"
common="$diamond/commonpb"
"$go" mod edit -droprequire="$a" -droprequire="$diamond/bpb" -droprequire="$common"
cp go.mod "$work/base.mod"
verify_diamond() {
    local order=$1 b_version=$2 c_version=$3
    local b="$diamond/bpb" c="$common"
    local targets=(./...)
    if [[ $b_version == v2.* ]]; then
        b="$b/v2"
        c="$c/v2"
        # Inspect both import trees before linking incompatible descriptors.
        targets=("$a" "$b")
    fi
    {
        cat "$work/base.mod"
        if [[ $order == a-first ]]; then
            echo "require $a v1.4.0"
            echo "require $b $b_version"
        else
            echo "require $b $b_version"
            echo "require $a v1.4.0"
        fi
    } > go.mod
    "$go" list -mod=mod -deps -test -f '{{with .Module}}{{.Path}}{{end}}' "${targets[@]}" |
        awk '/^example[.]com\/env\/gen\/go\//' | sort -u > "$work/selected"
    "$go" mod graph > "$work/graph"
    grep -Fx "$a@v1.4.0 $common@v1.2.0" "$work/graph"
    grep -Fx "$b@$b_version $c@$c_version" "$work/graph"
    local modules=()
    while IFS= read -r path; do
        modules+=("$path")
    done < "$work/selected"
    if [[ $c != "$common" ]]; then
        if "$publisher" check "${modules[@]}" > "$work/rejection" 2>&1; then
            echo "Unexpected success with incompatible C majors" >&2
            exit 1
        fi
        grep -Fx "incompatible schema majors: $common and $c" "$work/rejection"
        return
    fi
    "$publisher" check "${modules[@]}"
    local selected
    selected=$("$go" list -m -f '{{.Version}}' "$common")
    echo "Diamond $order with B $b_version selected C $selected"
    [[ $selected == "$c_version" ]]
    "$go" test -mod=readonly -count=1 ./...
    "$go" mod verify
}
verify_diamond a-first v1.8.0 v1.5.0
verify_diamond b-first v1.8.0 v1.5.0
verify_diamond a-first v1.7.0 v1.2.0
verify_diamond a-first v2.0.0 v2.0.0
