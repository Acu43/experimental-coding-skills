# Agent workflow and coding rules

How work with agents is phased and reviewed, and the design and coding rules it applies to code. For Claude and
for devs. Each line is something you can apply or check.
Written as instructions, not as a textbook: a rule, then the idiom that implements it.

| Path | What |
| --- | --- |
| `workflow/` | the `agent-workflow` skill: phases, approval, independent review, failure modes. Not only for code |
| `SKILL.md` | makes this folder loadable as the `code-design` skill; states precedence |
| `rules/core.md` | the 18 language-neutral rules, each marked `[default]` or `[gate]` |
| `rules/go.md` | Go: packages, naming, zero values, interfaces, generics, errors, concurrency, compatibility. Current to Go 1.27 |
| `rules/cpp.md` | C++: value semantics, no raw loops, type erasure, data structures, concurrency, contracts, exception guarantees |
| `rules/design.md` | design before implementation: what the design contains, walking skeleton, design review |
| `rules/agents.md` | the agent workflow applied to code: design phase, "Design first", code failure modes |
| `rules/contrasts.md` | median code next to what we write instead: pairs to recognise while writing |
| `rules/review.md` | the seven review passes and the report format |
| `review/` | the `quality-review` skill: runs the passes in `rules/review.md` |
| `examples/kv-cpp/` | a small C++ project laid out the way the rules ask: copy its shape |
| `examples/kv-go/` | the same project in Go, with a test that enforces the layers |
| `claude/` | your own Claude Code setup, linked into `~/.claude`: the global `CLAUDE.md`, the `quality-reviewer` agent, the quality-gate `Stop` hook |
| `QUALITY.md` | why each of these exists: what pushes an agent past median code, and the limits of each |
| `tools/check_rules.py` | the consistency check: `python3 -I tools/check_rules.py` |

## Using it

Three skills, each loaded only when its task comes up, and only its `SKILL.md` at first; the files it
names are read when a step needs them. The global `CLAUDE.md` is the one file read in every session.

```sh
R=/path/to/this/repo
ln -s $R            ~/.claude/skills/code-design
ln -s $R/review     ~/.claude/skills/quality-review
ln -s $R/workflow   ~/.claude/skills/agent-workflow
ln -s $R/claude/CLAUDE.md                  ~/.claude/CLAUDE.md
ln -s $R/claude/agents/quality-reviewer.md ~/.claude/agents/quality-reviewer.md
ln -s $R/claude/hooks/quality-gate.sh      ~/.claude/hooks/quality-gate.sh
```

The hook also needs one entry under `hooks.Stop` in `~/.claude/settings.json` (merge it; don't replace the
file): `{"hooks": [{"type": "command", "command": "~/.claude/hooks/quality-gate.sh", "timeout": 900}]}`.
A project opts in with an executable `.claude/quality-gate`.

Other ways in:

- **Claude Code, one project** — put it at `<project>/.claude/skills/code-design`, or add
  `@<path>/rules/core.md` to that project's `CLAUDE.md`.
- **Other agents** (Cursor, Copilot, Codex) — point the tool's rules file at `rules/core.md`, or copy it in as
  `AGENTS.md`.
- **Humans** — `rules/core.md` is the shortest complete statement; the two guides are the reference.

Precedence: the project's own rules, then these, then the language's standard canon. Never invention.

A project may fork these into its own skills in its own words. That is deliberate, and the project owns it;
this repository does not track those copies.

## Keeping it in sync

A rule is written **once** in `rules/core.md`. Each guide lands it in that language's own jargon, so the
wording differs on purpose and there is nothing to diff textually. Each landing carries an inline
`<!-- core:7 -->` marker next to the section that implements it; a rule that belongs only in `core.md` is
marked `<!-- core-only:11 reason -->` where it is defined.

`python3 -I tools/check_rules.py` fails if a core rule has no landing in a guide, if a marker names a rule
that does not exist, if a numbered rule list has a gap or a repeat, if a table row has the wrong column count,
or if a relative link is broken or leaves the repository. Run it after every edit. Adding a rule: write it in
`core.md` → land it in each guide → mark each landing → run the check.

## Publishing

```sh
git remote add origin git@github.com:<you>/<repo>.git
git push -u origin main
```

Anyone can then `git clone <repo> ~/.claude/skills/code-design` and have it active.
# experimental-coding-skills
