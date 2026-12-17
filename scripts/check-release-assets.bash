#!/bin/bash
# Usage: check-release-assets.bash DIR [--signed]
#
# Fails unless the files of DIR are exactly the files DIR/sha256sums.txt lists, plus (with
# --signed) a non-empty sha256sums.txt.sig, and each listed file matches its checksum. The release
# job runs it before it signs and again before it publishes, so an asset the signature does not
# cover is never released.
set -euo pipefail

dir=${1:?usage: check-release-assets.bash DIR [--signed]}
signed=${2:-}
cd "$dir"

skip=(! -name sha256sums.txt)
if [ "$signed" = "--signed" ]; then
  if [ ! -s sha256sums.txt.sig ]; then
    echo "::error::the release has no signature over its checksums"
    exit 1
  fi
  skip+=(! -name sha256sums.txt.sig)
elif [ -n "$signed" ]; then
  echo "::error::unknown argument: $signed"
  exit 1
fi

present=$(find . -mindepth 1 -maxdepth 1 "${skip[@]}" -printf '%f\n' | sort)
listed=$(cut -c67- sha256sums.txt | sort)
if [ "$present" != "$listed" ]; then
  echo "::error::the release assets are not exactly the files sha256sums.txt lists"
  printf 'assets:\n%s\nlisted:\n%s\n' "$present" "$listed"
  exit 1
fi
sha256sum --check --strict sha256sums.txt
