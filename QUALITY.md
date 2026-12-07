# Why an agent writes median code, and what in this setup pushes it higher

An agent's default is the most likely next token, and the most likely code is the average of everything it was
trained on: correct, flat, long functions, a `utils` folder, errors passed up unchanged. The rules in this
repository describe something better, but rules in a prompt are advice. Advice competes with habit, and it
loses when attention runs short: late in a long session, in the middle of a fix, when the task looks small.

So each lever below exists to do one of three things: **change the default** before the first line is written,
**make the better code the easy thing to copy**, or **take the check out of the agent's hands** so that it does
not depend on attention at all. The later in that list, the more it can be trusted.

## The levers

### 1. The global instructions — change the default

- **Where:** [`claude/CLAUDE.md`](claude/CLAUDE.md), linked as `~/.claude/CLAUDE.md`.
- **Why:** it is the only text guaranteed to be in context in every session, in every project, before anything
  else happens. A skill is loaded only if the agent decides to load it; this decides that it will.
- **What it does:** says "never median", sends multi-step work through the `agent-workflow` phases, and lists
  the seven things to do before and while writing code, ending with "run the checks and show the output".
- **Suggestion:** keep it short. Every line in it is read every time and dilutes the others; anything that
  belongs to one language or one project goes in a skill, not here.

### 2. Design before code — decide structure while it is cheap

- **Where:** [`rules/design.md`](rules/design.md); "Design first" in [`rules/agents.md`](rules/agents.md).
- **Why:** median code comes from starting with a function body. Once bodies exist, structure is whatever they
  happened to need, and changing it costs a rewrite. A tree, interfaces and a failure model cost minutes to
  change, and a reviewer can judge them before anything depends on them.
- **What it does:** the design (scaled to the change) is approved before any body; then a walking skeleton
  makes the build enforce the structure while there is no code yet to defend.
- **Suggestion:** approve the tree and the headers, not prose about them. A design that compiles cannot be
  vague.

### 3. Exemplars — make the better shape the one that gets copied

- **Where:** [`examples/kv-cpp`](examples/kv-cpp/ARCHITECTURE.md), [`examples/kv-go`](examples/kv-go/ARCHITECTURE.md).
- **Why:** an agent imitates what is in front of it far more reliably than it follows a description. In an
  empty repository the only thing in front of it is its own average. A small, complete project gives it
  something better to imitate: layers as build units, a pure core, I/O in one place, table tests, lint in the
  build, `ARCHITECTURE.md`.
- **Suggestion:** when a project of yours reaches a shape you are happy with, point the project's `CLAUDE.md`
  at it as the local exemplar. The nearest good example wins.

### 4. Contrasts — recognise the median pattern at the moment of writing

- **Where:** [`rules/contrasts.md`](rules/contrasts.md).
- **Why:** a rule says what to do; a pair shows what the agent was about to do instead. "When you are about to
  write the left side, write the right one" is easier to act on than any principle.
- **Suggestion:** every time you correct a piece of code twice for the same reason, that is a new pair.

### 5. The build enforces the structure — checks that do not need attention

- **Where:** core rule 18 and its landings; per-layer include roots and `VERIFY_INTERFACE_HEADER_SETS` in
  kv-cpp; `layers_test.go` in kv-go; `-Werror` and clang-tidy in the build.
- **Why:** a rule the compiler checks is followed on the hundredth change as well as the first. A layer that
  reaches sideways fails to build; a new package with no layer rule fails a test.
- **Limit:** a build can check direction and dependencies, not whether a name is good or a function does one
  job. Those stay with design and review.

### 6. Independent review — someone who does not share the author's assumptions

- **Where:** [`rules/review.md`](rules/review.md) (the seven passes), the `quality-review` skill
  ([`review/SKILL.md`](review/SKILL.md)), and the `quality-reviewer` agent ([`claude/agents/quality-reviewer.md`](claude/agents/quality-reviewer.md)).
- **Why:** an author reviews through the same assumptions that produced the code, so a self-review mostly
  confirms. A fresh context, ideally a different model, reading the tree before the code and the headers before
  the bodies, finds what the author cannot see. Separate passes keep one lens from crowding out the others, and
  "what I checked" per pass makes an empty review mean something.
- **What it does:** facts first (a red tool ends the review), then structure from names alone, interfaces
  without bodies, bodies against the contrasts, failure and safety, tests (with a planted bug), and a
  simplicity pass that argues for deleting things — the counterweight, so review does not only add structure.
- **Suggestion:** the author answers every finding with a fix or a rebuttal, on the record. A finding nobody
  answered is the one that comes back.

### 7. The quality gate — the agent cannot stop while the checks are red

- **Where:** [`claude/hooks/quality-gate.sh`](claude/hooks/quality-gate.sh), linked as `~/.claude/hooks/quality-gate.sh` and
  registered as a `Stop` hook in `~/.claude/settings.json`. A project opts in with an executable
  `.claude/quality-gate` at its root (this repository's own runs the rule check and builds and tests both
  examples).
- **Why:** "run build, tests and lint before handing over" is the instruction most often skipped, because the
  agent believes it is done. The hook runs the project's checks when the agent tries to finish; if they fail,
  it is sent back to work with the failing output. This is the one lever that does not depend on the agent at
  all.
- **Details:** it does nothing in projects without the file. It skips a working tree identical to the last
  one that passed, so a long session does not re-run a slow suite after every answer; committing does not
  bypass it. After three failed attempts in one turn it lets the stop through and tells you, so a gate that
  cannot pass never traps a session.
- **Limit:** it checks facts, not quality. Green checks are the floor; levers 2 and 6 are what raise the ceiling.
- **Suggestion:** keep a project's gate under a few minutes, and put only checks in it whose failure means the
  work is not done. A gate people learn to wait out gets switched off.

## Habits — what helps that is not a file

- **One task per session.** Quality drops as the context fills with unrelated work; the rules are still in it,
  but they are further away.
- **The most capable model and effort for design and review**, a cheaper one for mechanical work. A design
  mistake costs more than any amount of typing.
- **Correct once, then make it a rule and a check.** A correction lives in one conversation; a rule lives in
  every session, and a check needs nobody to remember the rule.
- **Ask for the design first, in so many words**, when a task looks small. "Small" is where the default takes
  over.

## Proposed, not built: a benchmark

The levers above are believed to work; nothing measures it. A benchmark would: give a fixed, small task (for
example "a rate limiter with a file-backed store") to a fresh session; run the `quality-reviewer` on the
result; record the findings by rule and severity; repeat after each change to the rules. It would show which
lever earns its place and which only adds text. It needs a design (task set, scoring, how to keep the task out
of the examples) before it is built.
