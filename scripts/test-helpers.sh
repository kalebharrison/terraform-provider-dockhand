#!/usr/bin/env bash
# shellcheck shell=bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

run() {
  echo "==> $*"
  "$@"
}

regex="$(/usr/bin/python3 scripts/acceptance-pr-ci-regex.py)"
case "${regex}" in
  TestAcc\(*\)) ;;
  *)
    echo "unexpected PR CI regex: ${regex}" >&2
    exit 1
    ;;
esac

run /usr/bin/python3 -m unittest discover -s scripts -p 'test_*.py'
