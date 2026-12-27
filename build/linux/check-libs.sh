#!/usr/bin/env bash
set -euo pipefail

for binary in "$@"; do
  libs="$(readelf -d "$binary")"
  for lib in libgtk-4.so.1 libwebkitgtk-6.0.so.4; do
    if ! grep -Fq "[$lib]" <<< "$libs"; then
      echo "$binary: missing dependency on $lib" >&2
      exit 1
    fi
  done
done
