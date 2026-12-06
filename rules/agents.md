# Agent workflow

Getting work out of coding agents without reading every line. Holds whether the intake is an issue tracker, a
conversation or a queue, and whether the agents are one model or five.

## Phases

Each ends in an artifact, because a phase with no artifact cannot be gated.

| Phase | Ends with | Approved by |
| --- | --- | --- |
| Intake | outcome + testable acceptance criteria | human |
| Specification | what changes, what is out of scope | human |
| Design | tree, interfaces, failure model, test plan ([design.md](design.md)) | human, before any body is written |
| Plan | steps, files, risks, test list | human, before any file is touched |
| Implementation | the change and its tests | the deterministic checks |
| Review | ranked findings, each with evidence | an independent agent |
| Apply | a fix or a rebuttal per finding | the reviewer who raised them |
| Integration | change set with evidence attached | human |

## Rules

- Hand over outcomes, not keystrokes. Prompting individual edits makes you the bottleneck.
- Separate exploring, deciding and doing. The cheapest place to fix a wrong approach is the plan.
- Write the decision down. A conversation is lost when the context fills; a file is not.
- The reviewer is independent and adversarial — separate context, ideally a different model. "Looks good"
  with no findings is a failed review.
- Arguments end at a deterministic check. A disagreement that cannot be settled mechanically produces a new
  check, not a verdict.
- Demand evidence. "Tests pass" is a claim; the command and its output is evidence.
- Bound every loop. Review → fix → review needs a round limit or it thrashes on taste.
- Each finding is closed by a fix with evidence or rebutted with a reason the reviewer accepts. Inspect *how*:
  a finding closed by editing the test rather than the code is a new defect wearing the old one's badge.
- One task, one change set. Parallelise by isolation — agents sharing a working tree is a data race.
- Anything you say twice belongs in a file the agent reads automatically.
- Agents copy the code around them more than they follow rules. A small exemplar, laid out the way you want,
  steers better than a page of prose; a check that fails the build steers best.
- Cheapest model that does the step reliably; the expensive one for design, security and final review.
- The human owns the merge. Review effort moves to boundaries; accountability does not move.

## Design first

Every task that adds code starts here, and an agent does it without being asked.

1. **Write the design before the code** ([design.md](design.md)), scaled to the change: the tree, the
   interfaces, the failure model, the test plan. Approved before any body is written; then a walking skeleton.
2. **Name it precisely**: layered, each layer hides the one below, the tree shows the layers, one component per
   file (core rule 18). "Clean code" is not a specification.
3. **Make the build enforce it**: one build unit per layer with its own include or import root; an upward
   dependency fails the build.
4. **Check the vocabulary**: a deny list per layer — no `socket` or `listen` under `http/` — run with the tests.
5. **Copy an exemplar**: point at a small, correctly layered tree; agents imitate what is around them.
6. **Review the tree alone**: the reviewer sees only folder and file names and must state the layers and their
   direction. If it cannot, the structure failed, whatever the code looks like.

## Approval

An approval names what was approved, by whom, and what they checked. Approve the smallest thing that decides
the rest — attention at the plan is worth ten times the same attention at the pull request. Three approvers,
not interchangeable: **tools** decide facts, an **independent agent** decides conformance to the plan, a
**human** decides intent, public interfaces, anything irreversible, and the merge. Approval is scoped and
expires: approving a plan does not approve the implementation, and a material change voids it. Silence is not
approval. A refusal names a reason and sends the work back to the phase that produced it. Write down once what
may proceed without a gate, by change type and blast radius, with a revocation path — that is the cure for
being asked twice. Refused twice on the same point means the disagreement is about the goal: escalate.

## Failure modes

- **Spec drift** — reasonable change, not the one asked for. Diff against the acceptance criteria.
- **Agreeable reviewer** — finds nothing, every time. Different model, fresh context, or an explicit
  "nothing found, here is what I checked".
- **Green-washing** — tests changed until they pass. Review the test diff separately.
- **Context exhaustion** — quality falls late in a long session. Artifacts on disk, one task per session.
- **Plan-free coding** — work starts in the editor. Make the plan a gated artifact.
- **Unbounded loop** — polishing forever, or two agents ping-ponging. Round limit, then escalate.
- **Rubber stamp** — approval is instant and always. Approve artifacts small enough to read.
- **Permission theatre** — every trivial step stops for a gate. Standing approvals, written and revocable.
- **Rule bloat** — guidelines applied everywhere; wrappers and layers around four-line functions. Ask what
  each abstraction buys *here*.
- **Local optimum** — each change is fine, the whole is incoherent. Someone owns the shape, not just diffs.

Loosely based on Anthropic's [Claude Code best practices](https://code.claude.com/docs/en/best-practices) and
[Building effective agents](https://www.anthropic.com/research/building-effective-agents) (2024), plus
spec-driven development as practised by [GitHub Spec Kit](https://github.com/github/spec-kit) (2025).
