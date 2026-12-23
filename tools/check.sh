#!/usr/bin/env bash
# just check: script syntax, and links between this repo's Markdown files.
# Read-only and offline, so web links are not checked.
set -uo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." || exit

problems=0
ok()   { echo "ok:   $*"; }
warn() { echo "warn: $*"; }
fail() { echo "FAIL: $*"; problems=$((problems + 1)); }

for f in tools/*.sh; do
    if bash -n -- "$f"; then ok "$f syntax"; else fail "$f syntax"; fi
done
if command -v shellcheck >/dev/null; then
    if shellcheck -x tools/*.sh; then ok "shellcheck"; else fail "shellcheck"; fi
else
    warn "shellcheck is not installed; skipped"
fi

# GitHub's heading anchors: lower case, punctuation dropped, spaces to dashes.
anchors() {
    sed -nE 's/^#+ +//p' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9 _-]//g; s/ /-/g'
}

mapfile -t docs < <(find . -name '*.md' -not -path './.git/*' | sed 's|^\./||' | sort)
for doc in "${docs[@]}"; do
    bad=0 count=0
    while read -r link; do
        [[ $link =~ ^(https?|mailto): ]] && continue
        count=$((count + 1))
        path=${link%%#*} target=$doc
        if [[ -n $path ]]; then target=$(dirname -- "$doc")/$path; fi
        if [[ ! -e $target ]]; then
            fail "$doc links to $link, which does not exist"
            bad=1
        elif [[ $link == *'#'* ]] && ! anchors "$target" | grep -qxF -- "${link#*#}"; then
            fail "$doc links to $link, but there is no such heading"
            bad=1
        fi
    done < <(grep -oE '\]\([^)]+\)' "$doc" | sed -E 's/^\]\(//; s/\)$//')
    ((bad)) || ok "$doc: $count local link(s)"
done

if ((problems)); then
    echo "$problems problem(s) found"
    exit 1
fi
echo "no problems found"
