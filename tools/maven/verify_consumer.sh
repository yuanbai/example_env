#!/usr/bin/env bash
# Exercise the staged publications with an independent Maven build.
set -euo pipefail

repo="${LOCAL_PUBLISH_ROOT:?}/maven-repo"
if [[ $repo != /* || ! -d $repo || ! -x ${JAVA_HOME:?}/bin/javac ]]; then
    echo "Expected a staged local Maven repository and a Bazel JDK" >&2
    exit 1
fi
path=${repo//%/%25}
path=${path//#/%23}
path=${path//\?/%3F}
repo_url="file://${path// /%20}"

# Dereference runfiles before Maven writes into the copied project.
work="${TEST_TMPDIR:?}/maven-verification"
mkdir "$work"
cp -RL "${CONSUMER_DIR:?}" "$work/consumer"
cd "$work"
printf '<settings/>\n' > settings.xml
export MAVEN_SKIP_RC=1 MAVEN_BASEDIR="$work/consumer"
unset MAVEN_ARGS MAVEN_OPTS
verify_consumer() {
    "${MAVEN_HOME:?}/bin/mvn" -B -ntp -C -s "$work/settings.xml" \
        -Dmaven.repo.local="$work/cache" -Dexample.repo.url="$repo_url" \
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
