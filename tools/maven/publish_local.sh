#!/usr/bin/env bash
# Publish only to the checkout's ignored file repository.
set -euo pipefail

if [[ $# -gt 1 || ( $# -eq 1 && $1 != --verify ) ]]; then
    echo "Usage: $0 [--verify]" >&2
    exit 2
fi

cd "$(dirname "$0")/../.."
repo="$(pwd -P)/out/maven-repo"
mkdir -p "$repo"
# Override any publishing destination inherited from the calling environment.
path=${repo//%/%25}
path=${path//#/%23}
path=${path//\?/%3F}
export MAVEN_REPO="file://${path// /%20}"
export GPG_SIGN=false
unset MAVEN_USER MAVEN_PASSWORD

package=//protobuf/com/example/playground/helloworld
bazel test --lockfile_mode=error //javatests/com/example/playground/helloworld:maven_artifacts_test
bazel run --lockfile_mode=error "$package:helloworld_proto.publish"
bazel run --lockfile_mode=error "$package:helloworld_grpc.publish"

# Publish the fixture releases separately. Each B was built with its own C.
diamond=//protobuf/com/example/playground/diamond
for release in v1_2 v1_5 v2_0; do
    bazel run --lockfile_mode=error "$diamond/$release/proto:common.publish"
    bazel run --lockfile_mode=error "$diamond/$release/proto:b.publish"
done
bazel run --lockfile_mode=error "$diamond/a/proto:a.publish"
printf 'Local Maven repository: %s\n' "$MAVEN_REPO"

if [[ $# -eq 0 ]]; then
    exit 0
fi

# Use the configured JDK and a clean Maven cache outside the checkout.
java_base=$(bazel cquery --lockfile_mode=error \
    'config(@rules_java//toolchains:current_java_runtime, target)' \
    --output=starlark --starlark:expr='providers(target)["TemplateVariableInfo"].variables["JAVABASE"]')
exec_root=$(bazel info execution_root)
export JAVA_HOME="$exec_root/$java_base"
test -x "$JAVA_HOME/bin/javac" || { echo "Missing JDK at $JAVA_HOME" >&2; exit 1; }
work=$(mktemp -d "${TMPDIR:-/tmp}/example-maven.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
cp -R examples/maven-consumer "$work/consumer"
cd "$work"

# Pin the verifier independently of any system-wide Maven installation.
maven=3.10.3
archive="apache-maven-$maven-bin.tar.gz"
sha512=7d3df2acfb4fd2a6e0e2bd19509e336484cc7c205e6c26bdba4cf5656a6513ee64d97e8de0350eb484b8e905c9b4b0058b9a14086293fed788599b593a3c16ff
curl -fsSL "https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/$maven/$archive" -o "$archive"
printf '%s  %s\n' "$sha512" "$archive" | shasum -a 512 -c -
tar -xzf "$archive"
printf '<settings/>\n' > settings.xml
unset MAVEN_ARGS
verify_consumer() {
    "$work/apache-maven-$maven/bin/mvn" -B -ntp -C -s "$work/settings.xml" \
        -Dmaven.repo.local="$work/cache" -Dexample.repo.url="$MAVEN_REPO" \
        -f consumer/pom.xml "$@"
}

# An unrelated resolution or compilation failure must never pass a negative case.
expect_rejection() {
    local b=$1 common=$2 diagnostic=$3 phase=${4:-validate}
    local log="$work/rejection.log"
    if verify_consumer -pl diamond "-Db.version=$b" "-Dcommon.version=$common" "$phase" >"$log" 2>&1; then
        echo "Unexpected success for B $b with C $common" >&2
        exit 1
    fi
    if ! grep -Fq "$diagnostic" "$log"; then
        cat "$log" >&2
        exit 1
    fi
    echo "Expected rejection for B $b with C $common: $diagnostic"
}

# The default reactor run includes A first and B second.
verify_consumer clean verify
verify_consumer -pl diamond -Pb-first clean verify
verify_consumer -pl diamond -Db.version=2.2.0 -Dcommon.version=1.2.0 clean verify
expect_rejection 2.3.0 1.2.0 'Require upper bound dependencies error for com.example:common-proto:1.2.0'
expect_rejection 2.2.0 1.5.0 'Pin the highest requested C' verify
expect_rejection 3.0.0 1.5.0 'Require upper bound dependencies error for com.example:common-proto:1.5.0'
expect_rejection 3.0.0 2.0.0 'Incompatible common-proto major'
