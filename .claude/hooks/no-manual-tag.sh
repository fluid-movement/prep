#!/bin/sh
# PreToolUse hook for the Bash tool: block creating or pushing version tags by hand.
# Releases go through `just release <version>`. Fails open when the input cannot be parsed.
cmd=$(jq -r '.tool_input.command // empty' 2>/dev/null) || exit 0
[ -n "$cmd" ] || exit 0

deny() {
    echo "Do not tag or push version tags by hand. Use 'just release <version>', which checks CI first, then push as it prints." >&2
    exit 2
}

tagname='(^|[[:space:]:/"'"'"'])v[0-9]'

if printf '%s\n' "$cmd" | grep -Eq 'git[^;&|]*[[:space:]]tag[[:space:]]'; then
    if ! printf '%s\n' "$cmd" | grep -Eq '[[:space:]](-[a-zA-Z]*[dl][a-zA-Z]*|--delete|--list)([[:space:]]|$)' &&
        printf '%s\n' "$cmd" | grep -Eq "$tagname"; then
        deny
    fi
fi

if printf '%s\n' "$cmd" | grep -Eq 'git[^;&|]*[[:space:]]push([[:space:]]|$)'; then
    if printf '%s\n' "$cmd" | grep -Eq -e '--(follow-)?tags([[:space:]]|$)' ||
        printf '%s\n' "$cmd" | grep -Eq "$tagname"; then
        deny
    fi
fi
exit 0
