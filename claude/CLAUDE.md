# Defaults for every project

Never write typical, median code. Code is written by agents and read by people; write for the reader.
A project's own CLAUDE.md and skills win where they are stricter or more specific.

## Before any multi-step task — code or not

Load the `agent-workflow` skill and follow its phases, scaled to the task. The design is approved before the
content is produced; the result is reviewed by an independent agent; every finding gets a fix or a rebuttal.
Why each of these exists: `/d/ai-w/skills-rules-coding/QUALITY.md`.

## Before writing or changing code

1. Load the `code-design` skill (`/d/ai-w/skills-rules-coding`) and the language guide.
2. **Design first** (`rules/design.md`): for anything that adds a file or module, write the tree, the
   interfaces with their contracts, the failure model and the test plan, and get them approved before any
   function body. Then a walking skeleton.
3. **Layered**: each layer hides the one below; the tree shows the layers and which way they depend; one
   component per file, named after it; the same thing has the same name everywhere; each layer translates the
   errors of the one below; the core does no I/O; `ARCHITECTURE.md` maps the tree (core rule 18).
4. **The build enforces the structure**: one build unit per layer with its own include or import root
   (C++: one CMake target each, never a shared `include/`); warnings and lint fail the build.
5. **Copy the exemplar's shape**: `/d/ai-w/skills-rules-coding/examples/kv-cpp` or `examples/kv-go`; while
   writing, check yourself against `rules/contrasts.md` (median pattern → what to write instead).
6. **Bodies**: one job each, a sequence of named actions at one level; guard clauses; a type with an invariant
   hides its representation; the standard library, then a library already in use, then your own.
7. **Before handing over**: run build, tests and lint and show the output; check the tree alone tells a reader
   the layers and their direction (rules 16–18). If it does not, the work is not done. A project with an
   executable `.claude/quality-gate` runs it automatically when you stop; a red gate sends you back to work.
8. **Review**: hand the change to the `quality-reviewer` agent (skill `quality-review`, `rules/review.md`), never
   review your own code in the same context; answer every finding with a fix or a rebuttal.
