#!/usr/bin/env bash
set -euo pipefail
#
# quality-gate.sh — a Claude Code Stop hook: the agent may not finish while the project's own checks are red.
#
# Why: rules in a prompt are advice the agent can forget; a gate that runs the build, tests and lint before
# the agent hands over cannot be forgotten. The rules say "run the checks before handing over"; this makes it so.
#
# Opt-in per project: the hook does nothing unless the project has an executable `.claude/quality-gate` at the
# root of its git repository. That file runs the checks and exits 0 only when all of them pass.
#
# Input:  the Stop hook JSON on stdin (fields used: cwd, stop_hook_active). Unreadable input counts as empty.
# Output: exit 2 with the failing output on stderr sends the agent back to work. After MAX_ATTEMPTS failed
#         attempts in one turn the stop is let through with a message to the user, so a gate that cannot pass
#         never traps a session. Exit 0 otherwise.
# State:  in the repository's git dir: the tree id of the last working tree that passed (an identical tree is
#         not checked again), and the count of failed attempts in the current turn.

readonly GATE=".claude/quality-gate"
readonly PASSED="quality-gate.passed-tree"
readonly FAILURES="quality-gate.failures"
readonly MAX_ATTEMPTS=3
readonly SHOWN_LINES=80

read_field() {
    local json="$1" field="$2"
    python3 -I -c 'import json, sys; print(json.loads(sys.argv[1]).get(sys.argv[2], ""))' "$json" "$field" \
        2>/dev/null || true
}

# The id of the tree `git add -A` would commit now, computed in a scratch index so the real one is untouched.
working_tree_id() {
    local git_dir="$1" scratch
    scratch="$(mktemp -p "$git_dir" quality-gate.index.XXXXXX)"
    cp "$git_dir/index" "$scratch" 2>/dev/null || true
    GIT_INDEX_FILE="$scratch" git add -A >/dev/null 2>&1
    GIT_INDEX_FILE="$scratch" git write-tree
    rm -f "$scratch"
}

# Runs the gate; on failure prints its tail to stderr and returns 1.
run_gate() {
    local output status=0
    output="$("./$GATE" 2>&1)" || status=$?
    (( status == 0 )) && return 0
    {
        echo "Quality gate failed ($GATE exited $status). Fix the cause; do not weaken a check to pass it."
        echo "Last $SHOWN_LINES lines:"
        tail -n "$SHOWN_LINES" <<<"$output"
    } >&2
    return 1
}

main() {
    local input cwd root git_dir tree failures
    input="$(cat)"
    cwd="$(read_field "$input" cwd)"
    cd "${cwd:-.}"
    root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
    cd "$root"
    [[ -x "$GATE" ]] || exit 0

    git_dir="$(git rev-parse --absolute-git-dir)"
    tree="$(working_tree_id "$git_dir")"
    [[ -f "$git_dir/$PASSED" && "$tree" == "$(cat "$git_dir/$PASSED")" ]] && exit 0

    # stop_hook_active is false on the first stop of a turn: a new turn starts with a clean count.
    [[ "$(read_field "$input" stop_hook_active)" == "True" ]] || rm -f "$git_dir/$FAILURES"

    if run_gate; then
        echo "$tree" >"$git_dir/$PASSED"
        rm -f "$git_dir/$FAILURES"
        exit 0
    fi

    failures=$(( $(cat "$git_dir/$FAILURES" 2>/dev/null || echo 0) + 1 ))
    echo "$failures" >"$git_dir/$FAILURES"
    (( failures < MAX_ATTEMPTS )) && exit 2
    printf '{"systemMessage": "Quality gate still failing after %d attempts; stopping anyway. Run %s to see why."}\n' \
        "$failures" "$GATE"
    exit 0
}

main "$@"
