---
name: code-design
description: Design and coding rules for writing or reviewing code in ANY language and ANY project - one job per function, short single-level bodies with guard clauses, encapsulation (a type with an invariant hides its representation; class vs struct), reuse before writing, a directory tree that shows the layers, where a helper belongs (function / module / library), layering and how to evaluate it, predictable call sites, every line states its intent, resource ownership and commit-last side effects, contracts, reproducible output where it matters, untrusted input and limits, defined failure outcomes, value semantics, no raw loops or raw synchronization. Load before writing or changing a source file, adding an exported API or module boundary, or reviewing a diff, when the project has no stricter guideline of its own.
---

# Code design rules

Read `rules/core.md` first: 18 language-neutral rules, each marked `[default]` or `[gate]`.

Before code that adds files, follow **Design first** in `rules/agents.md` and `rules/design.md`: the tree,
interfaces and failure model are designed, approved and build-enforced before any body is written. Three rules decide whether the result is readable at all, so check them before you write a line: **rule 16**,
one job per function or type at one level of abstraction; **rule 17**, a type with an invariant hides its
representation; and **rule 18**, the directory tree shows the layers and which way they depend. A pile of public structs moved around by free functions is not what "value semantics" means.

Then `rules/go.md` or `rules/cpp.md` for the language at hand. For any other language apply the core rules
directly and follow that language's own canon for the idiom — don't invent one.

While writing, [`rules/contrasts.md`](rules/contrasts.md) shows the median pattern next to what to write
instead; copy the shape of `examples/kv-cpp` or `examples/kv-go`. To review, use the `quality-review` skill
(`rules/review.md`). `rules/agents.md` is for running coding agents, not for writing code; `QUALITY.md` says
why each piece exists.

## Precedence

1. The project's own rules (`CLAUDE.md`, `AGENTS.md`, contributing guide, project skills).
2. These rules, where the project is silent.
3. The language's standard canon, where these are silent. Never invention.

A `[default]` rule is judgement: skip it where it earns nothing and say why in one line. A `[gate]` rule
covers what you cannot absorb being wrong about — destroyed data, a leaked secret, a trust boundary, two
implementations that must agree, anything irreversible — and is not weighed against convenience.

Apply the rules; don't quote them at the user. Cite one only when a reviewer would reasonably ask why.
