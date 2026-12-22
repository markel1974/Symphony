#!/bin/bash
# Fetches the (large, never committed) CPU test fixtures:
#  - SingleStepTests v1 JSON suites  -> testdata/sst/v1 (1604 files, ~1.5 GB)
#  - SingleStepTests 6502 v1 JSON    -> testdata/sst/6502/v1 (256 files, ~1 GB)
#  - ZEXDOC / ZEXALL exercisers      -> testdata/zex
set -e
cd "$(dirname "$0")/.."
mkdir -p testdata/sst/v1 testdata/zex

if [ ! -f testdata/sst/v1/00.json ]; then
  echo "downloading SingleStepTests v1 JSON suites..."
  base="https://raw.githubusercontent.com/SingleStepTests/z80/main/v1"
  curl -s "https://api.github.com/repos/SingleStepTests/z80/git/trees/main?recursive=1" \
  | python3 -c "
import json,sys
t = json.load(sys.stdin)
for e in t['tree']:
    if e['path'].startswith('v1/') and e['type']=='blob':
        print(e['path'].split('/',1)[1])
" \
  | while IFS= read -r n; do
      # Filenames contain spaces ("cb 06.json") and '#'/'%' characters:
      # percent-encode the name for the raw URL but keep the local name intact.
      enc=$(python3 -c "import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1]))" "$n")
      [ -f "testdata/sst/v1/$n" ] || curl -sfL --retry 3 "$base/$enc" -o "testdata/sst/v1/$n"
    done
  want=$(python3 -c "
import json,urllib.request
t = json.load(urllib.request.urlopen('https://api.github.com/repos/SingleStepTests/z80/git/trees/main?recursive=1'))
print(sum(1 for e in t['tree'] if e['type']=='blob' and e['path'].startswith('v1/')))
")
  have=$(ls testdata/sst/v1 | wc -l | tr -d ' ')
  echo "SST fixtures: $have/$want downloaded"
fi

# 6502 (NMOS) SingleStepTests: one file per opcode (00.json..ff.json, ~1 GB).
mkdir -p testdata/sst/6502/v1
if [ ! -f testdata/sst/6502/v1/ff.json ]; then
  echo "downloading SingleStepTests 6502 v1 JSON suites..."
  base="https://raw.githubusercontent.com/SingleStepTests/65x02/main/6502/v1"
  for i in $(seq 0 255); do printf "%02x\n" "$i"; done \
  | xargs -P 8 -I{} sh -c "[ -s testdata/sst/6502/v1/{}.json ] || curl -sfL --retry 3 '$base/{}.json' -o testdata/sst/6502/v1/{}.json"
  echo "6502 SST fixtures: $(ls testdata/sst/6502/v1/*.json | wc -l | tr -d ' ')/256 downloaded"
fi

if [ ! -f testdata/zex/zexdoc.com ]; then
  echo "downloading ZEXDOC/ZEXALL..."
  base="https://raw.githubusercontent.com/agn453/ZEXALL/main"
  curl -sfL --retry 3 "$base/zexdoc.com" -o testdata/zex/zexdoc.com
  curl -sfL --retry 3 "$base/zexall.com" -o testdata/zex/zexall.com
fi
echo "test fixtures ready"