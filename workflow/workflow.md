# Workflow for work done with agents

For any work an agent does that someone must be able to trust without redoing it: code, a document, research, a
design, a decision, an operational change. It holds whether the request arrives as a ticket, a conversation or
a queue, and whether the agents are one model or five.

## Phases

Each ends in an artifact, because a phase with no artifact cannot be gated. Skip a phase only when its
artifact would be empty, and say so.

| Phase | Ends with | Approved by |
| --- | --- | --- |
| Intake | the outcome wanted and how we will know it is done | human |
| Specification | what changes, what is out of scope | human |
| Design | the shape before the content — for code the structure and interfaces, for a document the outline and its claims, for research the questions and where the answers will come from | human, before the content is produced |
| Plan | steps, risks, and the checks that will decide "done" | human, before anything is changed |
| Do | the work and the output of its checks | the deterministic checks |
| Review | ranked findings, each with evidence | an independent agent |
| Apply | a fix or a rebuttal per finding | the reviewer who raised them |
| Integration | the result with its evidence attached | human |

## Rules

- Hand over outcomes, not keystrokes. Prompting individual edits makes you the bottleneck.
- Separate exploring, deciding and doing. The cheapest place to fix a wrong approach is the plan.
- Write the decision down. A conversation is lost when the context fills; a file is not.
- The reviewer is independent and adversarial — separate context, ideally a different model. "Looks good"
  with no findings is a failed review.
- Arguments end at a deterministic check. A disagreement that cannot be settled mechanically produces a new
  check, not a verdict.
- Demand evidence. "It works" is a claim; the command and its output, or the source and the quote, is evidence.
- Bound every loop. Review → fix → review needs a round limit or it thrashes on taste.
- Each finding is closed by a fix with evidence or rebutted with a reason the reviewer accepts. Inspect *how*:
  a finding closed by editing the test rather than the code is a new defect wearing the old one's badge.
- One task, one change set. Parallelise by isolation — two agents editing the same files is a data race.
- Anything you say twice belongs in a file the agent reads automatically.
- Agents copy the code around them more than they follow rules. A small exemplar, laid out the way you want,
  steers better than a page of prose; a check that fails the build steers best.
- Cheapest model that does the step reliably; the expensive one for design, security and final review.
- The human owns the merge. Review effort moves to boundaries; accountability does not move.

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
- **Green-washing** — the checks changed until they pass. Review changes to the checks separately.
- **Context exhaustion** — quality falls late in a long session. Artifacts on disk, one task per session.
- **Plan-free work** — work starts before the plan. Make the plan a gated artifact.
- **Unbounded loop** — polishing forever, or two agents ping-ponging. Round limit, then escalate.
- **Rubber stamp** — approval is instant and always. Approve artifacts small enough to read.
- **Permission theatre** — every trivial step stops for a gate. Standing approvals, written and revocable.
- **Rule bloat** — guidelines applied everywhere; wrappers and layers around four-line functions. Ask what
  each abstraction buys *here*.
- **Local optimum** — each change is fine, the whole is incoherent. Someone owns the shape, not just diffs.

Loosely based on Anthropic's [Claude Code best practices](https://code.claude.com/docs/en/best-practices) and
[Building effective agents](https://www.anthropic.com/research/building-effective-agents) (2024), plus
spec-driven development as practised by [GitHub Spec Kit](https://github.com/github/spec-kit) (2025).
