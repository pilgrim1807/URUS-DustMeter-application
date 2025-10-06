#!/usr/bin/env bash

set -euo pipefail

diff -x '.*' -r -q "common/bazel/rules/make_target/merged_data" "common/bazel/rules/make_target/testdata/expect"
