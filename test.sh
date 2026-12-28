#!/bin/sh
# Runs the package's tests with coverage: ./test.sh [binx test arguments]
#
# Every line must run (100%). The examples of RFC 8949 are in
# tests/vectors_test.bx.
set -eu
cd "$(dirname "$0")"

binx test --coverage --min 100 "$@"
