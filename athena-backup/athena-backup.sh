# Nightly copy of datasets to another pool.
#   athena-backup <where the copies go> <tree|only>:<source dataset>=<name of its copy> ...
# "tree" includes every dataset below the source, "only" does not.
# Takes one snapshot of each source, sends what changed, then checks that every
# dataset's new snapshot arrived. Deletes only its own nightly-* snapshots.
# Built by module.nix, which adds the bash strict mode and the PATH.
keep_source=2 # per dataset; the last one both sides have is always kept as well
keep_copy=30

dest=$1; shift
snap=nightly-$(date +%Y-%m-%d_%H%M%S)
failed=0

guid() { zfs get -H -o value guid "$1" 2>/dev/null || true; }
nightlies() { # newest first
  zfs list -H -t snapshot -d 1 -o name -S creation "$1" | { grep -E '@nightly-[0-9]{4}-[0-9]{2}-[0-9]{2}_[0-9]{6}$' || true; }
}
copied() { # <snapshot> <copy of its dataset>
  local there
  there=$(guid "$2@${1#*@}")
  [ -n "$there" ] && [ "$there" = "$(guid "$1")" ]
}
prune_source() { # <dataset> <copy>
  local s n=0 common='' list
  list=$(nightlies "$1")
  for s in $list; do if copied "$s" "$2"; then common=$s; break; fi; done
  [ -n "$common" ] || return 0 # the next copy may still need any of them
  for s in $list; do
    n=$((n + 1))
    if [ "$n" -gt "$keep_source" ] && [ "$s" != "$common" ]; then zfs destroy "$s" || return 1; fi
  done
}
prune_copy() { # <copy>
  local s n=0
  for s in $(nightlies "$1"); do
    n=$((n + 1))
    if [ "$n" -gt "$keep_copy" ]; then zfs destroy "$s" || return 1; fi
  done
}

# Without the disk, stop before making snapshots that would only pile up.
zfs list -H -o name "${dest%%/*}" >/dev/null || { echo "${dest%%/*} isn't there, so nothing was backed up"; exit 1; }
# Never mounted and read-only, so nothing can use a copy by mistake.
zfs list -H -o name "$dest" >/dev/null 2>&1 ||
  zfs create -o mountpoint=none -o canmount=off -o readonly=on -o compression=zstd "$dest"

for pair in "$@"; do
  kind=${pair%%:*}
  src=${pair#*:}; src=${src%%=*}
  dst=$dest/${pair#*=}
  case $kind in
    tree) below=(-r); recursive=(--recursive) ;;
    only) below=(); recursive=() ;;
    *) echo "FAILED: $pair doesn't start with tree: or only:"; failed=1; continue ;;
  esac
  if ! zfs snapshot "${below[@]}" "$src@$snap"; then
    echo "FAILED: could not take a snapshot of $src"; failed=1; continue
  fi
  syncoid "${recursive[@]}" --no-sync-snap --no-rollback --include-snaps='^nightly-' \
    --sendoptions='L c' --recvoptions='u' --quiet "$src" "$dst" || { echo "FAILED: copying $src"; failed=1; }

  for ds in $(zfs list -H -o name -t filesystem,volume "${below[@]}" "$src"); do
    copy=$dst${ds#"$src"}
    if copied "$ds@$snap" "$copy"; then
      prune_copy "$copy" || { echo "FAILED: removing old snapshots of $copy"; failed=1; }
    else
      echo "FAILED: $ds has no new copy"; failed=1
    fi
    prune_source "$ds" "$copy" || { echo "FAILED: removing old snapshots of $ds"; failed=1; }
  done
done

[ "$failed" = 0 ] || exit 1
echo "$snap" > "$STATE_DIRECTORY/last-good"
echo "all copies are complete: $snap"
