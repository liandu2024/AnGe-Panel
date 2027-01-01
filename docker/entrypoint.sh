#!/usr/bin/env sh
set -eu

APP_DIR="/app"
DATA_DIR="${ANGE_DATA_DIR:-/data}"
DEFAULT_CONF_DIR="${APP_DIR}/defaults/conf"

# Create persistent dirs
mkdir -p "${DATA_DIR}/database" "${DATA_DIR}/runtime/temp"

# Publish whole directories when possible. On retry another writer may have
# already populated a subtree, so merge only missing files into real directories.
merge_seed() (
  for item in "$1"/* "$1"/.[!.]* "$1"/..?*; do
    [ -e "$item" ] || [ -L "$item" ] || continue
    dest="$2/${item##*/}"
    if [ -L "$dest" ]; then
      echo "Cannot seed through symlink: $dest" >&2
      exit 1
    elif [ ! -e "$dest" ]; then
      mv "$item" "$dest"
    elif [ -d "$item" ] && [ -d "$dest" ]; then
      merge_seed "$item" "$dest"
    elif [ ! -f "$item" ] || [ ! -f "$dest" ]; then
      echo "Incompatible seed destination: $dest" >&2
      exit 1
    fi
  done
)

# Copy into a private staging directory first. A failed copy must not leave a
# partial database or a nonempty uploads directory that prevents a retry.
seed_directory() (
  source_dir="$1"
  target_dir="$2"
  # Same marker as initialize/database/seed.go. Unmarked nonempty directories
  # are user data, including volumes that predate this seeding protocol.
  pending="$target_dir/.ange-panel-seed-pending"
  if [ -L "$pending" ] || { [ -e "$pending" ] && [ ! -f "$pending" ]; }; then
    echo "Invalid seed marker: $pending" >&2
    exit 1
  fi
  if [ ! -d "$source_dir" ]; then
    if [ -f "$pending" ]; then
      echo "Missing seed source for unfinished copy: $source_dir" >&2
      exit 1
    fi
    mkdir -p "$target_dir"
    return
  fi
  if [ -d "$target_dir" ]; then
    if [ ! -f "$pending" ]; then
      entries="$(ls -A "$target_dir")"
      if [ -n "$entries" ] && { [ "$entries" != ".gitkeep" ] || [ "$target_dir" != "${DATA_DIR}/uploads" ]; }; then
        return 0
      fi
      (umask 077; set -C; : > "$pending")
    fi
    # An existing directory may itself be a bind mount.
    stage="$(mktemp -d "$target_dir/.seed.XXXXXX")"
  else
    stage="$(mktemp -d "${DATA_DIR}/.seed.XXXXXX")"
  fi
  trap 'rm -rf "$stage"' EXIT
  trap 'exit 1' INT TERM
  cp -a "$source_dir" "$stage/content"
  if [ ! -e "$target_dir" ]; then
    mv "$stage/content" "$target_dir"
  else
    merge_seed "$stage/content" "$target_dir"
    rm -f "$pending"
  fi
)

# If this is a fresh volume, initialize config/db from image defaults/seed
# 1) conf
if [ -d "${DEFAULT_CONF_DIR}" ]; then
  seed_directory "${DEFAULT_CONF_DIR}" "${DATA_DIR}/conf"
elif [ ! "${APP_DIR}/conf" -ef "${DATA_DIR}/conf" ]; then
  seed_directory "${APP_DIR}/conf" "${DATA_DIR}/conf"
fi

# 2) database
if [ ! -e "${DATA_DIR}/database/database.db" ] && [ ! -L "${DATA_DIR}/database/database.db" ]; then
  if [ -f "${APP_DIR}/seed/database/database.db" ]; then
    db_tmp="$(mktemp "${DATA_DIR}/database/.seed.XXXXXX")"
    trap 'rm -f "$db_tmp"' EXIT
    trap 'exit 1' INT TERM
    cp "${APP_DIR}/seed/database/database.db" "$db_tmp"
    test -s "$db_tmp"
    mv "$db_tmp" "${DATA_DIR}/database/database.db"
    trap - EXIT INT TERM
  fi
fi

# 3) uploads (only if empty)
seed_directory "${APP_DIR}/seed/uploads" "${DATA_DIR}/uploads"

# Link runtime paths expected by the app (relative ./conf ./database ./uploads ./runtime)
link_dir() {
  src="$1"; dst="$2"
  if [ -L "${src}" ]; then
    rm -f "${src}" 2>/dev/null || true
    ln -s "${dst}" "${src}"
    return
  fi
  if [ -e "${src}" ]; then
    # Do not delete a real directory: it may be a legacy user bind mount.
    return
  fi
  ln -s "${dst}" "${src}"
}

link_dir "${APP_DIR}/conf" "${DATA_DIR}/conf"
link_dir "${APP_DIR}/database" "${DATA_DIR}/database"
link_dir "${APP_DIR}/uploads" "${DATA_DIR}/uploads"
link_dir "${APP_DIR}/runtime" "${DATA_DIR}/runtime"

exec "$@"
