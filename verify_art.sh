#!/bin/bash
# The animated view must carry colour and Unicode, --ascii must switch the
# glyphs off without touching the plain transcript, and the live panel must
# keep the facility names whole.
#
# The animated view is only visible on a terminal, so it is captured through a
# pty. A pipe is not a terminal and the app turns colour off for it, so the
# capture has to be a real terminal.
#
# The capture runs through cmd/ptycap, which sets the window size BEFORE the
# child starts. "script -q" does not: it leaves the child with the parent's
# size, so it silently measures the wrong width. Do not use it here.
cd "$(dirname "$0")" || exit 1
export GOWORK=off
export GOFLAGS=-mod=readonly
fails=0
ok(){ printf '  PASS  %s\n' "$1"; }
bad(){ printf '  FAIL  %s\n' "$1"; fails=$((fails+1)); }
chk(){ if [ "$1" = "0" ]; then ok "$2"; else bad "$2"; fi; }

# The fixtures this script depends on. A missing fixture is a FAILURE, never a
# skip: a check that skips and still reports green is not a check.
for f in cmd/ptycap testdata/fakebin/rclone; do
  if [ ! -e "$f" ]; then
    printf '  FAIL  the fixture %s is missing\n' "$f"
    printf '\n1 CHECK(S) FAILED\n'
    exit 1
  fi
done
# Build the pty harness once, into the project, so the capture uses the same
# binary the checks measure.
go build -o .ptycap ./cmd/ptycap || { printf '  FAIL  cmd/ptycap does not build\n'; exit 1; }

capture(){ # capture <outfile> <cols> <rows> <args...>
  local out="$1" w="$2" h="$3"; shift 3
  ./.ptycap "$w" "$h" ./s3show "$@" >"$out" 2>/dev/null
}

# The last frame: the screen is cleared and redrawn on every tick.
#
# The renderer repaints only the rows that changed, so it moves the cursor to
# the row it writes next. A cursor move starts a new row, so it is turned
# into a newline before the other escape sequences are stripped: without it
# two rows are glued into one line and the line looks wider than the
# terminal is.
lastframe(){ # lastframe <raw> <out>
  LC_ALL=C perl -0777 -ne 'my @f=split(/\x1b\[2J/); print $f[-1]' "$1" \
    | LC_ALL=C perl -pe 's/\e\[[0-9;]*H/\n/g; s/\e\[[0-9;?]*[A-Za-z]//g; s/\r//g' > "$2"
}
# The widest line, counted in CELLS and not in bytes.
widest(){ # widest <frame>
  LC_ALL=C perl -CSD -ne 'chomp; my $n = length($_); print "$n\n" if $n > 0' "$1" \
    | sort -n | tail -1
}

echo "== the animated view carries colour =="
capture /tmp/vt-color.txt 80 24 copy --speed 3
n=$(LC_ALL=C perl -ne 'while(/(\e\[38;5;\d+m|\e\[38;2;[\d;]+m)/g){print "$1\n"}' /tmp/vt-color.txt | wc -l | tr -d ' ')
[ "$n" -gt 0 ]; chk $? "the animated view writes colour sequences ($n found)"

echo "== the animated view carries Unicode =="
u=$(LC_ALL=C perl -CSD -ne 'while(/([\x{2500}-\x{257F}\x{2580}-\x{259F}\x{25A0}-\x{25FF}\x{25CF}\x{00B7}])/g){print "$1\n"}' /tmp/vt-color.txt | wc -l | tr -d ' ')
[ "$u" -gt 0 ]; chk $? "the animated view writes Unicode box and block characters ($u found)"

echo "== --ascii turns the Unicode off, and the colour is still there =="
capture /tmp/vt-ascii.txt 80 24 copy --speed 3 --ascii
u2=$(LC_ALL=C perl -CSD -ne 'while(/([\x{2500}-\x{257F}\x{2580}-\x{259F}\x{25A0}-\x{25FF}\x{25CF}\x{00B7}])/g){print "$1\n"}' /tmp/vt-ascii.txt | wc -l | tr -d ' ')
[ "$u2" -eq 0 ]; chk $? "--ascii writes no Unicode box or block characters ($u2 found)"
n2=$(LC_ALL=C perl -ne 'while(/(\e\[38;5;\d+m|\e\[38;2;[\d;]+m)/g){print "$1\n"}' /tmp/vt-ascii.txt | wc -l | tr -d ' ')
[ "$n2" -gt 0 ]; chk $? "--ascii still writes colour ($n2 found)"

echo "== --no-color turns the colour off, and the Unicode is still there =="
capture /tmp/vt-nocolor.txt 80 24 copy --speed 3 --no-color
n3=$(LC_ALL=C perl -ne 'while(/(\e\[38;5;\d+m|\e\[38;2;[\d;]+m)/g){print "$1\n"}' /tmp/vt-nocolor.txt | wc -l | tr -d ' ')
[ "$n3" -eq 0 ]; chk $? "--no-color writes no colour sequences ($n3 found)"
u3=$(LC_ALL=C perl -CSD -ne 'while(/([\x{2500}-\x{257F}\x{2580}-\x{259F}\x{25A0}-\x{25FF}\x{25CF}\x{00B7}])/g){print "$1\n"}' /tmp/vt-nocolor.txt | wc -l | tr -d ' ')
[ "$u3" -gt 0 ]; chk $? "--no-color still writes Unicode ($u3 found)"

echo "== the plain transcript is byte-identical to the pre-round baseline =="
for c in show copy cat tree dna; do
  ./s3show $c --no-color --plain >/tmp/vt-$c.txt 2>/dev/null
  if diff -q .plain-baseline/$c.txt /tmp/vt-$c.txt >/dev/null 2>&1; then
    ok "the $c transcript is unchanged"
  else
    bad "the $c transcript CHANGED"
  fi
done

echo "== the plain transcript is ASCII with --ascii too =="
for c in show copy cat tree dna; do
  ./s3show $c --no-color --plain --ascii >/tmp/vt-a-$c.txt 2>/dev/null
  if diff -q .plain-baseline/$c.txt /tmp/vt-a-$c.txt >/dev/null 2>&1; then
    ok "the $c transcript is unchanged with --ascii"
  else
    bad "the $c transcript CHANGED with --ascii"
  fi
done

echo "== the plain transcript carries no escape byte and no artwork glyph =="
# A letter that is not ASCII is allowed: the names of the facilities come
# from the scenario, and a name may carry one. A glyph of the artwork is
# not: it needs a font the reader may not have.
artwork='\x{2500}-\x{257F}\x{2580}-\x{259F}\x{25A0}-\x{25FF}\x{00B7}'
for c in show demo copy cat tree dna; do
  ./s3show $c --no-color --plain >/tmp/vt-p.txt 2>/dev/null
  esc=$(LC_ALL=C tr -cd '\033' </tmp/vt-p.txt | wc -l | tr -d ' ')
  art=$(LC_ALL=C perl -CSD -ne "while(/([$artwork])/g){print \"\$1\\n\"}" /tmp/vt-p.txt | wc -l | tr -d ' ')
  [ "$esc" -eq 0 ]; chk $? "the $c transcript carries no escape byte ($esc found)"
  [ "$art" -eq 0 ]; chk $? "the $c transcript carries no artwork glyph ($art found)"
done

echo "== the plain live writers carry no escape byte and no non-ASCII byte =="
export FAKE_RCLONE_LOG=/tmp/s3show-fake-rclone.log
for c in "live listremotes" "live cat --remote prod" "live tree --remote prod" "live copyto --remote prod --src /etc/hosts"; do
  PATH="$PWD/testdata/fakebin:$PATH" ./s3show $c >/tmp/vt-lp.txt 2>/dev/null
  esc=$(LC_ALL=C tr -cd '\033' </tmp/vt-lp.txt | wc -l | tr -d ' ')
  non=$(LC_ALL=C perl -CSD -ne 'while(/([^\x00-\x7f])/g){print "$1\n"}' /tmp/vt-lp.txt | wc -l | tr -d ' ')
  [ "$esc" -eq 0 ]; chk $? "'$c' carries no escape byte ($esc found)"
  [ "$non" -eq 0 ]; chk $? "'$c' carries no non-ASCII byte ($non found)"
done

echo "== the live panel keeps the facility names whole =="
# The live topology needs 48 cells for the names to stay whole. Below that
# the topology is dropped rather than drawn with a name cut in half.
for w in 80 120; do
  PATH="$PWD/testdata/fakebin:$PATH" ./.ptycap "$w" 40 ./s3show live copyto \
    --remote prod --src /etc/hosts >/tmp/vt-live-$w.txt 2>/dev/null
  lastframe /tmp/vt-live-$w.txt /tmp/vt-live-frame-$w.txt
  missing=""
  for n in oslo bergen trondheim skien tromsø; do
    grep -q "$n" /tmp/vt-live-frame-$w.txt || missing="$missing $n"
  done
  [ -z "$missing" ]; chk $? "at ${w} columns every facility name is shown whole${missing:+ (missing:$missing)}"
  # The widest line must fit the terminal it was given. This is the check
  # that script -q could never make: it produced the same width at every
  # requested size, so it could not fail at the width it claimed to test.
  widest=$(widest /tmp/vt-live-frame-$w.txt); widest=${widest:-0}
  [ "$widest" -le "$w" ]; chk $? "at ${w} columns the widest line is ${widest} cells (limit $w)"
done

echo "== every line fits the terminal in cells =="
for sz in "80 24" "120 40"; do
  set -- $sz; w=$1; h=$2
  capture /tmp/vt-size.txt "$w" "$h" copy --speed 2
  lastframe /tmp/vt-size.txt /tmp/vt-frame.txt
  widest=$(widest /tmp/vt-frame.txt); widest=${widest:-0}
  [ "$widest" -le "$w" ]; chk $? "at ${w}x${h} the widest line is $widest cells (limit $w)"
done

echo "== the help documents --ascii =="
./s3show --help 2>/dev/null | grep -q -- '--ascii'; chk $? "--help documents --ascii"

echo "== the commands exit as they should =="
for c in "--help" "--version" "show" "demo" "copy" "cat" "tree" "dna"; do
  ./s3show $c --no-color --plain >/dev/null 2>&1; chk $? "'$c' exits 0"
done
./s3show nosuchcommand >/dev/null 2>&1; [ $? -ne 0 ]; chk $? "an unknown command exits nonzero"

echo "== --ascii is accepted, and rejected when it carries a value =="
./s3show --ascii demo --no-color --plain >/dev/null 2>&1; chk $? "--ascii before the command word is accepted"
./s3show demo --ascii --no-color --plain >/dev/null 2>&1; chk $? "--ascii after the command word is accepted"
./s3show --ascii --no-color demo --plain >/dev/null 2>&1; chk $? "--ascii with --no-color is accepted"
./s3show --ascii=true demo >/dev/null 2>&1; [ $? -ne 0 ]; chk $? "--ascii=true exits nonzero"
out=$(./s3show --ascii=true demo 2>&1); echo "$out" | grep -qi traceback; [ $? -ne 0 ]; chk $? "--ascii=true prints no traceback"

echo "== the capture file is written, and it is plain =="
./s3show show --no-color --plain --capture /tmp/vt-cap.txt >/dev/null 2>&1; chk $? "--capture exits 0"
[ -s /tmp/vt-cap.txt ]; chk $? "the capture file is not empty ($(wc -l </tmp/vt-cap.txt | tr -d ' ') lines)"
esc=$(LC_ALL=C tr -cd '\033' </tmp/vt-cap.txt | wc -l | tr -d ' ')
[ "$esc" -eq 0 ]; chk $? "the capture file carries no escape byte ($esc found)"
diff -q .plain-baseline/show.txt /tmp/vt-cap.txt >/dev/null 2>&1; chk $? "the capture file is the plain transcript"

echo "== the live commands fail with one friendly line =="
for c in "live listremotes" "live cat --remote doesnotexist" "live tree --remote doesnotexist" "live copyto --remote doesnotexist --src /etc/hosts"; do
  # No rclone on the PATH at all: the app must say so in one line.
  out=$(PATH=/usr/bin:/bin ./s3show $c 2>&1); rc=$?
  [ "$rc" -ne 0 ]; chk $? "'$c' exits nonzero (rc=$rc)"
  n=$(printf '%s\n' "$out" | grep -c .)
  [ "$n" -eq 1 ]; chk $? "'$c' prints one line ($n)"
  printf '%s' "$out" | grep -qi traceback; [ $? -ne 0 ]; chk $? "'$c' has no traceback"
done

rm -f .ptycap
echo
if [ $fails -eq 0 ]; then echo "ALL ROUND CHECKS PASSED"; else echo "$fails CHECK(S) FAILED"; fi
exit $fails
