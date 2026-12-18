#!/bin/zsh
# Sync the worktree z80 package into the z80check scratch module and build.
set -e
setopt null_glob
SRC=/Users/tinmr305/.local/share/opencode/worktree/feadd0/z80-cycle-accurate/src/hardware/z80
DST=/private/var/folders/5j/nnclws2d2cl3h3qx59r0whj00000gn/T/opencode/z80check

# Remove every .go/.py from the destination, then re-copy the current sources.
# This guarantees the scratch module mirrors the worktree exactly (no stale
# files from deleted op_*.go / table*.go / instructions.go, etc.).
rm -f "$DST"/*.go
rm -f "$DST"/*.py

for f in "$SRC"/*.go; do
  base=$(basename "$f")
  sed \
    -e 's#github.com/markel1974/symphony/src/kernel/component#z80check/kernel/component#g' \
    -e 's#github.com/markel1974/symphony/src/references#z80check/references#g' \
    -e 's#github.com/markel1974/symphony/src/registry#z80check/registry#g' \
    "$f" > "$DST/$base"
done
echo "synced"