#!/usr/bin/env bash
# Run the whole test matrix: every module loadout against every Foundry version.
#
# One run already covers all the versions — they share a relay and the suites
# iterate them — so the matrix is one run per variant, not one per cell. Each
# run lands its captures in docs/examples/matrix/<variant>/v<major>/.
#
# Foundry-version coverage does not depend on the database backend, so the full
# variant x version x backend cross-product would repeat the same work for no
# gain. The default shape is therefore:
#   - every variant on SQLite, across the given versions (these are the runs
#     that write the captures);
#   - one added Postgres pass, POSTGRES_VARIANT across the same versions, which
#     covers the migrations, the Postgres SQL paths and the Postgres-gated Go
#     tests. It leaves docs/examples alone: a second backend writes the same
#     content the SQLite runs already wrote.
# The other variants on Postgres are not covered. Set DB_BACKENDS to change it.
#
# Usage:
#   scripts/test-matrix.sh                      # every variant, versions 12 13 14
#   scripts/test-matrix.sh 13 14                # every variant, those versions
#   VARIANTS="midi-off" scripts/test-matrix.sh  # one variant
#   DB_BACKENDS="sqlite postgres" scripts/test-matrix.sh   # full cross-product
#
# Env:
#   VARIANTS         — space-separated variant ids (default: every generated one)
#   DB_BACKENDS      — space-separated backends; every variant runs on each one.
#                      Unset uses the default shape above.
#   POSTGRES_VARIANT — variant for the added Postgres pass (default: the first)
#   SKIP_POSTGRES    — 1 to run the SQLite sweep alone
#   KEEP_GOING       — 1 to continue after a run fails
#   SKIP_UNIT        — 1 to skip the unit layers, which run once for the matrix
#   FOUNDRY_V<major>_BUILD — pin one exact build, e.g. FOUNDRY_V14_BUILD=14.367,
#                      passed through to each run. Unset follows the major tag,
#                      so the build depends on the day. Each cell records the
#                      build it used in its _cell.json.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

VERSIONS=("$@")
if [ ${#VERSIONS[@]} -eq 0 ]; then
  VERSIONS=(12 13 14)
fi

# Default to whatever generate-foundry-configs declares.
if [ -n "${VARIANTS:-}" ]; then
  read -ra VARIANT_LIST <<< "$VARIANTS"
else
  ids="$(cd "$REPO_DIR" && npx --no-install tsx -e \
    'import { variantIds } from "./scripts/generate-foundry-configs"; console.log(variantIds().join(" "))')" \
    || { echo "ERROR: could not read variant ids from generate-foundry-configs" >&2; exit 1; }
  read -ra VARIANT_LIST <<< "$ids"
fi

# Build the run list. One entry per run, as "<backend>|<variant>".
declare -a RUNS=()
if [ -n "${DB_BACKENDS:-}" ]; then
  read -ra BACKEND_LIST <<< "$DB_BACKENDS"
  for backend in "${BACKEND_LIST[@]}"; do
    for variant in "${VARIANT_LIST[@]}"; do RUNS+=("${backend}|${variant}"); done
  done
else
  for variant in "${VARIANT_LIST[@]}"; do RUNS+=("sqlite|${variant}"); done
  if [ "${SKIP_POSTGRES:-}" != "1" ]; then
    RUNS+=("postgres|${POSTGRES_VARIANT:-${VARIANT_LIST[0]}}")
  fi
fi

RESULTS_DIR="$REPO_DIR/test-results/matrix"
mkdir -p "$RESULTS_DIR"

echo "=== Test matrix ==="
echo "  Versions: ${VERSIONS[*]}"
echo "  Variants: ${VARIANT_LIST[*]}"
echo "  Runs:     ${#RUNS[@]} (${RUNS[*]})"
echo "  Cells:    $(( ${#VERSIONS[@]} * ${#RUNS[@]} ))"
echo ""

# Variant-independent, so run once for the whole matrix.
if [ "${SKIP_UNIT:-}" != "1" ]; then
  echo "--- Unit layers (once for the whole matrix) ---"
  "$SCRIPT_DIR/run-unit-layers.sh" || exit 1
  echo ""
fi

declare -a FAILED=()
declare -a PASSED=()

for run in "${RUNS[@]}"; do
  backend="${run%%|*}"
  variant="${run##*|}"
  # SQLite keeps the historical log name, so existing tooling still finds it.
  if [ "$backend" = "sqlite" ]; then
    log="$RESULTS_DIR/${variant}.log"
  else
    log="$RESULTS_DIR/${variant}-${backend}.log"
  fi
  echo "--- ${variant} on ${backend} (versions ${VERSIONS[*]}) -> ${log#$REPO_DIR/} ---"

  set +e
  SKIP_UNIT=1 TEST_VARIANT="$variant" DB_BACKEND="$backend" \
    "$SCRIPT_DIR/test-docker-multi.sh" "${VERSIONS[@]}" > "$log" 2>&1
  rc=$?
  set -e

  if [ $rc -eq 0 ]; then
    PASSED+=("${variant}/${backend}")
    echo "    passed"
  else
    FAILED+=("${variant}/${backend}")
    echo "    FAILED (exit $rc) — last lines:"
    sed 's/\x1b\[[0-9;]*m//g' "$log" | grep -E "✕|ERROR|Setup failed|Tests:" | tail -8 | sed 's/^/      /'
    if [ "${KEEP_GOING:-}" != "1" ]; then
      echo ""
      echo "Stopping. Set KEEP_GOING=1 to run the remaining runs anyway."
      break
    fi
  fi
  echo ""
done

echo "=== Matrix finished ==="
echo "  Passed: ${PASSED[*]:-none}"
echo "  Failed: ${FAILED[*]:-none}"
echo ""
echo "  Cells captured:"
for variant in "${VARIANT_LIST[@]}"; do
  for cell in "$REPO_DIR/docs/examples/matrix/$variant"/*/; do
    [ -d "$cell" ] || continue
    # _cell.json is the cell's metadata, not a capture. It names the exact
    # Foundry build, which the cell name (a bare major) does not.
    # No _cell.json in the version-independent "common" cell. Under
    # `set -o pipefail` a failed sed here would end the whole script before
    # it reports its verdict, thus the file is tested first.
    build=""
    if [ -f "$cell/_cell.json" ]; then
      build="$(sed -n 's/.*"foundry": *"\([^"]*\)".*/\1/p' "$cell/_cell.json" | head -n1)"
    fi
    printf '    %-10s %-8s %s files  Foundry %s\n' "$variant" "$(basename "$cell")" \
      "$(find "$cell" -name '*.json' ! -name '_cell.json' | wc -l)" "${build:-unknown}"
  done
done

[ ${#FAILED[@]} -eq 0 ]
