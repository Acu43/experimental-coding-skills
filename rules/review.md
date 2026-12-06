# Reviewing for quality

Why this exists: an author — human or agent — reviews their own work through the same assumptions that produced
it, and an agent's default is the median. A review that finds nothing proves nothing. So the review is done by
someone else (a fresh context, ideally a different model), in separate passes that each look through one lens,
and every pass reports what it checked, not only what it found.

The passes run in order, cheapest and most decisive first. A failing pass 1 stops the review: there is nothing
to judge until the facts are green.

## Pass 1 — Facts (tools decide)

Run the build with warnings as errors, the tests, the linter and the layer checks; paste the commands and their
output. Anything red is the first finding and ends the review. No judgement call in a later pass may overrule a
tool.

## Pass 2 — Structure, from the names alone (core rules 11, 18)

Look only at the directory tree, the build units and `ARCHITECTURE.md` — no file contents. Write down the
layers, what each provides, and the direction they depend in. Then compare with the approved design.
- Can you name the layers from the tree? If not, that is the finding.
- Is each layer its own build unit with its own include or import root?
- Does any folder or file need "and" to describe it? Any `util`, `common`, `helpers`, `manager`?
- Does the same thing have the same name in folder, namespace or package, file and type?

## Pass 3 — Interfaces, without the bodies (core rules 2, 5, 9, 14, 17)

Read only the public headers or exported identifiers.
- Could a caller use each operation correctly without reading its body? Is the contract written down?
- Does each layer speak only its own vocabulary — in names, in types, and in its errors?
- Is every type with an invariant a class with hidden representation, and every plain record a plain record?
- Is the surface the smallest that does the job? Every public name is a promise.

## Pass 4 — Bodies (core rules 4, 6, 8, 16; the language guide; [contrasts.md](contrasts.md))

- Is each function one job, a sequence of named actions at one level, with guard clauses and shallow nesting?
- Does any body match the left side of a pair in [contrasts.md](contrasts.md)?
- Hand-rolled loops, spelled-out types, or old idioms where the standard has something better? Reinvented
  something the standard library or an existing dependency already provides?
- Does every line state its intent — no silently discarded results, no unexplained empty `catch`?

## Pass 5 — Failure and safety (core rules 7, 8, 12, 13, 14)

- Every failure has a named outcome, translated at each boundary it crosses.
- Resources are owned, released in one place, and commits come last.
- Input from outside is bounded and parsed into types at the boundary; the core does no I/O.
- Shared mutable state, locks, threads: documented, minimal, and tested under a race detector.

## Pass 6 — Tests (core rule 10)

- Do the tests follow the contract — boundaries, failure paths, invariants — as table rows?
- Read the test diff on its own: was a test weakened or rewritten to pass? That is a defect, not a fix.
- Would a planted bug in each layer fail a test? If unsure, plant one and run it.

## Pass 7 — Simplicity, the opposing view

Argue for deleting things: a layer that hides nothing, a wrapper around four lines, a speculative option, an
abstraction with one user. Review must not only add structure; this pass is the counterweight.

## The report

- Findings ranked by severity: a `[gate]` rule broken first, then `[default]` rules, then nits.
- Each finding: `file:line`, the rule, what is wrong, why it matters, and the fix — with evidence (tool output,
  a quoted line, or the planted bug that survived).
- For every pass, one line on what was checked, even when nothing was found.
- The author answers each finding with a fix or a rebuttal; the reviewer accepts or rejects each rebuttal.
