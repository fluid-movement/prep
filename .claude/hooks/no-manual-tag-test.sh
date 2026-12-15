#!/bin/sh
# Tests for no-manual-tag.sh: `just hooks-test`.
dir=$(cd "$(dirname "$0")" && pwd)
fail=0
check() { # want (0 allow, 2 deny), json
    printf '%s' "$2" | "$dir/no-manual-tag.sh" >/dev/null 2>&1
    got=$?
    if [ "$got" != "$1" ]; then echo "FAIL want=$1 got=$got: $2"; fail=1; fi
}
cmd() { printf '{"tool_input":{"command":"%s"}}' "$1"; }
for c in 'git tag v1.2.3' 'git tag -a v0.6.0 -m x' 'git push origin v1.2.3' 'git push origin refs/tags/v1.0.0' \
    'git push --tags' 'git push origin main --follow-tags' 'git status && git tag v2.0.0'; do
    check 2 "$(cmd "$c")"
done
for c in 'git tag -l' 'git tag --list' "git tag -l 'v*'" 'git tag -d v1.2.3' 'git tag --delete v1.2.3' 'git tag' \
    'git push origin main' 'git push' 'just release v1.2.3' 'ls'; do
    check 0 "$(cmd "$c")"
done
check 0 'not json'
check 0 ''
check 0 '{"tool_input":{}}'
[ "$fail" = 0 ] && echo "hooks-test ok"
exit "$fail"
