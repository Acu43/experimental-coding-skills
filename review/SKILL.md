---
name: quality-review
description: Multi-pass quality review of code or a design against the code-design rules - facts (build, tests, lint), structure from the tree alone, interfaces without bodies, bodies, failure and safety, tests, and a simplicity pass that argues for deletion - reported as ranked findings with evidence and what each pass checked. Use when reviewing a diff, a change set, a design or a whole project, and in the Review phase of the agent workflow. Not for reviewing your own just-written code in the same context; hand that to the quality-reviewer agent.
---

# Quality review

Follow `../rules/review.md` pass by pass, with the code-design rules (`../rules/core.md`, the language guide,
`../rules/contrasts.md`) as the standard.

If you wrote the code under review in this conversation, do not review it here: your context carries the
assumptions that produced it. Hand it to the `quality-reviewer` agent, which starts fresh.
