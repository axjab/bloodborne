#!/usr/bin/env bash
# Tell when this repo has updates, and get them. The justfile uses it.
#
#   update.sh check    before every just command: show known updates, look for new ones in the background
#   update.sh fetch    the background part of check
#   update.sh status   for doctor: "current", "behind <commits>" or "unknown"
#   update.sh pull     get the updates
set -euo pipefail

readonly FETCH_SECONDS=10
readonly STATUS_WAIT_SECONDS=5
# Time for `just update` to finish, so that it causes no popup.
readonly NOTIFY_DELAY_SECONDS=2

main() {
    script=$(realpath "${BASH_SOURCE[0]}")
    cd "$(dirname "$script")/.."
    if ! git_dir=$(git rev-parse --absolute-git-dir 2>/dev/null); then
        if [[ ${1:-} != check ]]; then
            echo 'This copy was not made with git clone, so it cannot be updated.' >&2
        fi
        exit 1
    fi
    result_file=$git_dir/update-check-result
    notified_file=$git_dir/update-check-notified
    # Held during a fetch, so that status and pull can wait for its result.
    # fetch inherits it locked; opening the file again would unlock it.
    if [[ ${1:-} != fetch ]]; then
        exec 9>>"$git_dir/update-check.lock"
    fi

    case ${1:-} in
        check)
            show_known_updates
            start_background_fetch
            ;;
        fetch)
            fetch_quietly
            exec 9>&-
            sleep "$NOTIFY_DELAY_SECONDS"
            notify_once
            ;;
        status)
            print_status
            ;;
        pull)
            require_fresh_fetch
            pull_updates
            ;;
        *)
            echo 'Usage: update.sh check|fetch|status|pull' >&2
            exit 2
            ;;
    esac
}

show_known_updates() {
    local count bold='' yellow='' reset=''
    count=$(count_updates)
    if [[ $count == 0 || ! -t 2 ]]; then
        return
    fi
    if [[ -z ${NO_COLOR:-} ]]; then
        bold=$'\e[1m' yellow=$'\e[33m' reset=$'\e[0m'
    fi
    # just captures stdout here.
    echo "$yellow↓ ${bold}Update available$reset$yellow · $(describe "$count") · run ${bold}just update$reset$yellow or git pull$reset" >&2
}

# How many commits the last fetch found that are not here yet. 0 without an upstream branch.
count_updates() {
    git rev-list --count 'HEAD..@{upstream}' 2>/dev/null || echo 0
}

describe() {
    if [[ $1 == 1 ]]; then
        echo '1 new change'
    else
        echo "$1 new changes"
    fi
}

start_background_fetch() {
    if flock --nonblock 9; then
        # Inherits the lock.
        setsid --fork "$script" fetch </dev/null >/dev/null 2>&1
    fi
}

fetch_quietly() {
    local ssh
    ssh=$(git config core.sshCommand || echo ssh)
    # Never ask for a password: nobody is looking.
    if GIT_TERMINAL_PROMPT=0 GIT_ASKPASS=true GIT_SSH_COMMAND="$ssh -o BatchMode=yes -o ConnectTimeout=5" \
        timeout "$FETCH_SECONDS" git fetch --quiet --no-auto-maintenance 9>&-; then
        echo ok >"$result_file"
    else
        echo failed >"$result_file"
    fi
}

# One popup for each new state of the upstream branch. The line in the terminal stays until the update is in.
notify_once() {
    local count newest
    count=$(count_updates)
    if [[ $count == 0 ]] || ! command -v notify-send >/dev/null; then
        return
    fi
    newest=$(git rev-parse '@{upstream}')
    if [[ -e $notified_file && $(<"$notified_file") == "$newest" ]]; then
        return
    fi
    notify-send --app-name=Bloodborne --icon=software-update-available \
        "Bloodborne: update available" "$(describe "$count"). Run: just update"
    echo "$newest" >"$notified_file"
}

print_status() {
    local count fetched=no
    if flock --wait "$STATUS_WAIT_SECONDS" 9 && last_fetch_worked; then
        fetched=yes
    fi
    count=$(count_updates)
    if [[ $count != 0 ]]; then
        echo "behind $count"
    elif [[ $fetched == yes ]]; then
        echo current
    else
        echo unknown
    fi
}

last_fetch_worked() {
    [[ -e $result_file && $(<"$result_file") == ok ]]
}

require_fresh_fetch() {
    # `just update` has just started a fetch through check.
    if ! flock --wait "$((FETCH_SECONDS + 5))" 9 || ! last_fetch_worked; then
        echo 'Could not fetch the updates. Check the network, or run git fetch to see the error.' >&2
        exit 1
    fi
}

pull_updates() {
    local count before
    count=$(count_updates)
    if [[ $count == 0 ]]; then
        echo 'Already up to date.'
        return
    fi
    before=$(git rev-parse HEAD)
    if ! git merge --ff-only --quiet '@{upstream}' 9>&-; then
        echo 'Not updated: this copy has its own changes in the way. Nothing was lost; see git status.' >&2
        exit 1
    fi
    echo "Updated, $(describe "$count"):"
    git --no-pager log --format='  %s' "$before..HEAD"
    suggest_restart "$before" tools/pad.py nightwatch-pad 'just pad on'
    suggest_restart "$before" tools/record.sh nightwatch-recorder 'just record on'
}

# A running service keeps the old version until it is turned on again.
suggest_restart() { # old commit, script, service, command
    if ! git diff --quiet "$1" HEAD -- "$2" && systemctl --user --quiet is-active "$3"; then
        echo "Run $4 to use the new version of it, but not during a game."
    fi
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    main "$@"
fi
