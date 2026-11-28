#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'HELP'
olfoxOS user-data backup (safe staging restore)

Create:
  olfoxos-backup create --output /path/backup.tar.gz --include ~/Documents [--include ~/Pictures]
Verify:
  olfoxos-backup verify /path/backup.tar.gz
List:
  olfoxos-backup list /path/backup.tar.gz
Restore to an EMPTY staging directory only:
  olfoxos-backup restore /path/backup.tar.gz --to /path/restore-staging

Only explicitly included paths inside the current user's home directory are
accepted. Credential stores and common secret directories are refused. The
backup contains a SHA-256 sidecar. Restore never writes directly into HOME and
never overwrites existing files. Inspect the staging tree before moving files.
HELP
}
fail() { echo "olfoxos-backup: $*" >&2; exit 2; }

safe_archive_members() {
  local archive="$1" member listing
  listing="$(tar -tzf "$archive")" || fail 'archive listing failed'
  while IFS= read -r member; do
    [[ -n "$member" ]] || continue
    [[ "$member" != /* && "$member" != .. && "$member" != ../* && "$member" != */../* && "$member" != */.. ]] || fail "unsafe archive member: $member"
    [[ "$member" == BACKUP-MANIFEST.txt || "$member" == payload || "$member" == payload/* ]] || fail "unexpected archive member: $member"
  done <<< "$listing"
  # Refuse symlinks and hard links. This avoids link-based extraction escapes.
  if tar -tvzf "$archive" | awk 'substr($0,1,1) == "l" || substr($0,1,1) == "h" { found=1 } END { exit !found }'; then
    fail 'archive contains links; link entries are not restored'
  fi
}

verify_archive() {
  local archive="$1" checksum
  [[ -f "$archive" && ! -L "$archive" ]] || fail "not a regular archive: $archive"
  [[ -f "$archive.sha256" && ! -L "$archive.sha256" ]] || fail 'SHA-256 sidecar is missing'
  (cd "$(dirname "$archive")" && sha256sum --check "$(basename "$archive").sha256") >/dev/null || fail 'SHA-256 checksum mismatch'
  gzip -t "$archive" || fail 'gzip stream is corrupt'
  safe_archive_members "$archive"
  echo 'PASS: checksum, gzip stream and archive paths verified.'
}

command_name="${1:-}"
[[ -n "$command_name" ]] || { usage >&2; exit 2; }
shift
case "$command_name" in
  --help|-h) usage; exit 0 ;;
  verify)
    [[ $# -eq 1 ]] || fail 'verify requires one archive path'
    verify_archive "$(realpath -e "$1")"
    ;;
  list)
    [[ $# -eq 1 ]] || fail 'list requires one archive path'
    archive="$(realpath -e "$1")"
    verify_archive "$archive"
    tar -tzf "$archive"
    ;;
  restore)
    [[ $# -eq 3 && "$2" == --to ]] || fail 'restore syntax: restore ARCHIVE --to EMPTY_DIRECTORY'
    archive="$(realpath -e "$1")"
    destination="$3"
    [[ ! -L "$destination" ]] || fail 'restore destination must not be a symlink'
    mkdir -p "$destination"
    destination="$(realpath -e "$destination")"
    [[ -d "$destination" && ! -L "$destination" ]] || fail 'restore destination is not a real directory'
    [[ -z "$(find "$destination" -mindepth 1 -maxdepth 1 -print -quit)" ]] || fail 'restore destination must be empty; no files were changed'
    verify_archive "$archive"
    tar --no-same-owner --no-same-permissions -xzf "$archive" -C "$destination"
    echo "Restored into staging directory: $destination/payload"
    echo 'No files in the current home directory were overwritten.'
    ;;
  create)
    output=''
    includes=()
    while (($#)); do
      case "$1" in
        --output) [[ $# -ge 2 ]] || fail '--output requires a path'; output="$2"; shift 2 ;;
        --include) [[ $# -ge 2 ]] || fail '--include requires a path'; includes+=("$2"); shift 2 ;;
        *) fail "unknown create option: $1" ;;
      esac
    done
    [[ -n "$output" ]] || fail 'create requires --output'
    ((${#includes[@]} > 0)) || fail 'create requires at least one --include path'
    command -v realpath >/dev/null 2>&1 || fail 'realpath is required'
    command -v tar >/dev/null 2>&1 && command -v gzip >/dev/null 2>&1 && command -v sha256sum >/dev/null 2>&1 || fail 'tar, gzip and sha256sum are required'
    home_real="$(realpath -e "${HOME:?HOME is not set}")"
    output_parent="$(dirname "$output")"
    [[ -d "$output_parent" ]] || fail "output directory does not exist: $output_parent"
    output_parent="$(realpath -e "$output_parent")"
    output="$output_parent/$(basename "$output")"
    [[ ! -e "$output" && ! -L "$output" ]] || fail 'output already exists; refusing to overwrite'
    [[ ! -e "$output.sha256" && ! -L "$output.sha256" ]] || fail 'checksum sidecar already exists; refusing to overwrite'
    [[ ! -e "$output.sha256" && ! -L "$output.sha256" ]] || fail 'checksum sidecar already exists; refusing to overwrite'
    [[ "$output" != "$home_real"/* ]] || {
      for item in "${includes[@]}"; do
        item_real="$(realpath -e "$item")" || fail "include path does not exist: $item"
        [[ "$output" != "$item_real" && "$output" != "$item_real"/* ]] || fail 'output must not be inside an included path'
      done
    }
    relative_items=()
    for item in "${includes[@]}"; do
      item_real="$(realpath -e "$item")" || fail "include path does not exist: $item"
      [[ "$item_real" == "$home_real"/* ]] || fail "include must be inside HOME: $item"
      rel="${item_real#"$home_real"/}"
      case "/$rel/" in
        */.ssh/*|*/.gnupg/*|*/.pki/*|*/.aws/*|*/.azure/*|*/.local/share/keyrings/*|*/.config/gcloud/*|*/.config/gh/hosts.yml/*)
          fail "refusing credential-bearing path: $rel" ;;
      esac
      [[ -d "$item_real" || -f "$item_real" ]] || fail "include must be a regular file or directory: $item"
      [[ ! -L "$item_real" ]] || fail "include path must not be a symlink: $item"
      if find "$item_real" -type l -print -quit | grep -q .; then
        fail "included path contains a symlink; remove it or select regular files individually: $item"
      fi
      if find "$item_real" -type f -links +1 -print -quit | grep -q .; then
        fail "included path contains hard-linked files; select regular files individually: $item"
      fi
      relative_items+=("$rel")
    done
    temp="$(mktemp -d)"
    trap 'rm -rf -- "$temp"' EXIT
    mkdir -p "$temp/payload"
    manifest="$temp/BACKUP-MANIFEST.txt"
    {
      echo 'olfoxOS user-data backup'
      echo 'format_version=1'
      echo "created_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
      echo 'restore_mode=empty-staging-directory-only'
      echo 'excluded=.cache,Trash,node_modules,credential-stores,symlinks'
      printf 'included=%s\n' "${relative_items[@]}"
    } > "$manifest"
    tar --transform='s|^|payload/|' --exclude='*/.cache' --exclude='.cache' \
      --exclude='*/.local/share/Trash' --exclude='.local/share/Trash' \
      --exclude='*/node_modules' --exclude='node_modules' \
      --exclude='*/.ssh' --exclude='.ssh' --exclude='*/.gnupg' --exclude='.gnupg' \
      --exclude='*/.pki' --exclude='.pki' --exclude='*/.aws' --exclude='.aws' \
      --exclude='*/.azure' --exclude='.azure' --exclude='*/.local/share/keyrings' --exclude='.local/share/keyrings' \
      --exclude='*/.config/gcloud' --exclude='.config/gcloud' \
      -C "$home_real" -cf "$temp/payload.tar" -- "${relative_items[@]}"
    # Use a regular uncompressed tar for predictable append semantics.
    tar -rf "$temp/payload.tar" -C "$temp" BACKUP-MANIFEST.txt
    gzip -n -c "$temp/payload.tar" > "$output.partial"
    mv "$output.partial" "$output"
    (cd "$output_parent" && sha256sum "$(basename "$output")" > "$(basename "$output").sha256")
    verify_archive "$output"
    echo "Backup created: $output"
    echo "Checksum: $output.sha256"
    ;;
  *) usage >&2; fail "unknown command: $command_name" ;;
esac
