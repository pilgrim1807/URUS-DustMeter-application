#!/usr/bin/env bash

set -euo pipefail

diff -x '.*' -r -q "${1}" "${2}"
