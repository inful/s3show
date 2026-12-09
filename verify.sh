#!/bin/bash
# Full acceptance check for s3show. Run from /Users/inful/s3show.
cd /Users/inful/s3show || exit 1
export PATH=$PATH:/opt/homebrew/bin
export GOWORK=off
export GOFLAGS=-mod=readonly
export GOPROXY=file:///Users/inful/go/pkg/mod/cache/download
export GOSUMDB=off
export GOPRIVATE='*'
fails=0
ok(){ printf '  PASS  %s\n' "$1"; }
bad(){ printf '  FAIL  %s\n' "$1"; fails=$((fails+1)); }
chk(){ if [ "$1" = "0" ]; then ok "$2"; else bad "$2"; fi; }

echo "== build =="
go build ./... 2>/tmp/e; chk $? "go build ./..."
go vet ./... 2>/tmp/e; chk $? "go vet ./..."
go build -o s3show ./cmd/s3show 2>/tmp/e; chk $? "go build -o s3show ./cmd/s3show"
grep -qE '^go 1\.24\.[0-1]$' go.mod; chk $? "go.mod directive is go 1.24.0 or lower: $(grep -m1 '^go ' go.mod)"

echo "== commands that must succeed =="
./s3show --help >/dev/null 2>/tmp/e; chk $? "./s3show --help"
./s3show show --no-color --plain >/dev/null 2>/tmp/e; chk $? "./s3show show --no-color --plain"
./s3show demo --no-color --plain --speed 8 >/dev/null 2>/tmp/e; chk $? "./s3show demo --no-color --plain --speed 8"
./s3show cat --no-color --plain >/dev/null 2>/tmp/e; chk $? "./s3show cat --no-color --plain"
./s3show tree --no-color --plain >/dev/null 2>/tmp/e; chk $? "./s3show tree --no-color --plain"
./s3show --no-color >/tmp/s3show-out.txt 2>/tmp/e; chk $? "./s3show --no-color"

echo "== no ANSI bytes =="
for f in /tmp/s3show-out.txt; do
  if LC_ALL=C grep -q $'\x1b' "$f"; then bad "$f has an ESC byte"; else ok "$f has no ESC byte"; fi
done
for c in "show" "demo --speed 8" "cat" "tree"; do
  ./s3show $c --no-color --plain >/tmp/p.txt 2>/dev/null
  if LC_ALL=C grep -q $'\x1b' /tmp/p.txt; then bad "plain '$c' has an ESC byte"; else ok "plain '$c' has no ESC byte"; fi
done
./s3show show --no-color --plain --capture /tmp/cap.txt >/dev/null 2>&1
if LC_ALL=C grep -q $'\x1b' /tmp/cap.txt; then bad "capture file has an ESC byte"; else ok "capture file has no ESC byte"; fi
[ -s /tmp/cap.txt ]; chk $? "capture file is not empty ($(wc -l < /tmp/cap.txt) lines)"

echo "== live commands must fail nicely (rclone is not installed) =="
for c in "live cat --remote doesnotexist" "live tree --remote doesnotexist" "live listremotes" "live copyto --remote doesnotexist --src /etc/hosts"; do
  out=$(./s3show $c 2>&1); rc=$?
  [ $rc -ne 0 ]; chk $? "'$c' exits nonzero (rc=$rc)"
  n=$(printf '%s' "$out" | wc -l); [ "$n" -le 1 ]; chk $? "'$c' prints one line ($n)"
  case "$out" in *Traceback*|*"goroutine "*) bad "'$c' shows a traceback";; *) ok "'$c' has no traceback";; esac
done

echo "== bad usage =="
./s3show --nonsense >/dev/null 2>&1; [ $? -ne 0 ]; chk $? "unknown flag exits nonzero"
./s3show nosuchcommand >/dev/null 2>&1; [ $? -ne 0 ]; chk $? "unknown command exits nonzero"
./s3show --speed notanumber >/dev/null 2>&1; [ $? -ne 0 ]; chk $? "bad --speed exits nonzero"

echo "== no python left =="
n=$(find . -name '*.py' -not -path './.scratch/*' | wc -l | tr -d ' '); [ "$n" = "0" ]; chk $? "no .py files ($n)"
[ ! -d s3show_lib ]; chk $? "s3show_lib is gone"
[ ! -d cmd/probe ]; chk $? "cmd/probe is gone"
[ ! -f probe ]; chk $? "probe binary is gone"

echo
if [ $fails -eq 0 ]; then echo "ALL CHECKS PASSED"; else echo "$fails CHECK(S) FAILED"; fi
exit $fails
