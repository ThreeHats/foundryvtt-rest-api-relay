#!/usr/bin/env bash
# Pins the quicksilvervtt-lite config schema that the test configs are checked
# against (test/foundry-configs/foundry-config.schema.json).
#
# Usage:
#   scripts/fetch-lite-schema.sh <lite checkout path>   # copy from a checkout
#   scripts/fetch-lite-schema.sh <lite tag>             # download from a tag
#
# It also writes foundry-config.schema.json.source, which names the commit or
# the tag and the sha256 of the file.
set -euo pipefail

src=${1:?usage: fetch-lite-schema.sh <lite checkout path | lite tag>}
REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="$REPO_DIR/test/foundry-configs/foundry-config.schema.json"
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

if [ -d "$src" ]; then
  # The recorded commit must hold exactly this file.
  git -C "$src" show HEAD:setup/foundry-config.schema.json > "$tmp"
  origin="commit $(git -C "$src" rev-parse HEAD)"
else
  curl -fsSL "https://raw.githubusercontent.com/ThreeHats/quicksilvervtt-lite/$src/setup/foundry-config.schema.json" -o "$tmp"
  origin="tag $src"
fi

# A download can give an error page. Keep the pinned file unless this is JSON.
python3 -c 'import json, sys; json.load(open(sys.argv[1]))' "$tmp"

if command -v sha256sum >/dev/null 2>&1; then
  sum="$(sha256sum "$tmp" | cut -d' ' -f1)"
else
  sum="$(shasum -a 256 "$tmp" | cut -d' ' -f1)"
fi
cp "$tmp" "$out"
chmod 644 "$out"
printf 'quicksilvervtt-lite %s\nsha256 %s\n' "$origin" "$sum" > "$out.source"
echo "# foundry-config.schema.json: quicksilvervtt-lite $origin, sha256 $sum"
