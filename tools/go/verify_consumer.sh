#!/usr/bin/env bash
# Exercise the published modules using standalone Go projects in the test sandbox.
set -euo pipefail

go="$GOROOT/bin/go"
work="$TEST_TMPDIR/go-consumer"
mkdir -p "$work/public" "$work/home" "$work/tmp"
export HOME="$work/home" GOTMPDIR="$work/tmp" GOPATH="$work/gopath" GOCACHE="$work/build-cache"
export GOMODCACHE="$work/module-cache"
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOFLAGS=-modcacherw CGO_ENABLED=0
export GOPRIVATE= GONOPROXY=none GONOSUMDB=example.com/env/gen/go GOSUMDB=sum.golang.org

file_url() {
    local path=${1//%/%25}
    path=${path//#/%23}
    path=${path//\?/%3F}
    path=${path//,/%2C}
    path=${path//|/%7C}
    printf 'file://%s' "${path// /%20}"
}

# Seed the empty test cache once, exclusively with the public runtime modules.
cp -L "$ROOT_GO_MOD" "$ROOT_GO_SUM" "$work/public/"
(
    cd "$work/public"
    export GOPROXY=https://proxy.golang.org
    "$go" mod download google.golang.org/grpc google.golang.org/protobuf \
        google.golang.org/genproto/googleapis/rpc golang.org/x/net golang.org/x/sys golang.org/x/text
)
cmp "$ROOT_GO_SUM" "$work/public/go.sum"

# Resolve all remaining dependencies through the freshly staged file proxy.
export GOPROXY="$(file_url "$LOCAL_PUBLISH_ROOT/go-proxy")"
cp -RL "$CONSUMER_DIR" "$work/consumer"
chmod -R u+w "$work/consumer"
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
    cmp "$CONSUMER_DIR/$project/go.mod" "$work/consumer/$project/go.mod"
    cmp "$CONSUMER_DIR/$project/go.sum" "$work/consumer/$project/go.sum"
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
        if "$GO_PUBLISHER" check "${modules[@]}" > "$work/rejection" 2>&1; then
            echo "Unexpected success with incompatible C majors" >&2
            exit 1
        fi
        grep -Fx "incompatible schema majors: $common and $c" "$work/rejection"
        return
    fi
    "$GO_PUBLISHER" check "${modules[@]}"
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
