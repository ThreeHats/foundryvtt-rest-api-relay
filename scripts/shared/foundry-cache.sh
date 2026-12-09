#!/usr/bin/env bash
# Shared by test-docker.sh and test-docker-multi.sh: makes the Foundry download
# cache writable for the container user.

# open_harness_cache <cache dir> <harness cache dir> <image>...
#
# The runtime uid of the Foundry image changes between builds (seen going from
# 421 to node). The subdir of an earlier run then has mode 755 under the old
# owner, and the new container cannot write its CACHEDIR.TAG. The host user does
# not own those files either, thus a root helper container does a recursive
# chmod. Each image is tried in turn until one has a chmod that works.
#
# The helper runs only when the cache dir is the harness cache dir. A cache dir
# that you set with FOUNDRY_CACHE_DIR is yours to keep writable: a recursive
# chmod there can open files that other tools share. When the function cannot
# tell that the two dirs are the same one, it does not start the helper.
open_harness_cache() {
  local cache_dir="$1" harness_dir="$2" image resolved_cache resolved_harness
  shift 2
  command -v docker >/dev/null 2>&1 || return 0
  [ -n "$(ls -A "$cache_dir" 2>/dev/null)" ] || return 0
  resolved_cache="$(_physical_dir "$cache_dir")" || resolved_cache=""
  resolved_harness="$(_physical_dir "$harness_dir")" || resolved_harness=""
  if [ -z "$resolved_cache" ]; then
    echo "Warning: cannot resolve the cache dir $cache_dir. No chmod of its contents." >&2
    return 0
  fi
  if [ "$resolved_cache" != "$resolved_harness" ]; then
    echo "Warning: $cache_dir is not the harness cache dir. No chmod of its contents: keep them writable for the container user." >&2
    return 0
  fi
  for image in "$@"; do
    docker run --rm --user 0 --entrypoint chmod -v "$cache_dir":/cache \
      "$image" -R a+rwX /cache >/dev/null 2>&1 && return 0
  done
  return 0
}

# _physical_dir <dir>
#
# Prints the path of a directory with each symbolic link resolved. Fails with
# no output when the directory is absent or closed. `realpath -m` is not in
# use: the realpath of BSD and macOS has no -m option.
_physical_dir() {
  (CDPATH='' cd -- "$1" 2>/dev/null && pwd -P)
}
