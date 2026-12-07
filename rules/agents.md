# Agent workflow for code

The workflow itself — phases, who approves each, independent review, apply, failure modes — is general and
lives in the `agent-workflow` skill ([`../workflow/workflow.md`](../workflow/workflow.md)). For code it means:

| Phase | For code it ends with |
| --- | --- |
| Design | the tree, the interfaces, the failure model and the test plan ([design.md](design.md)), approved before any body is written |
| Do | the change, its tests, and the output of build, tests and lint |
| Review | the passes in [review.md](review.md), run by someone other than the author (the `quality-reviewer` agent): ranked findings with evidence |

## Design first

Every task that adds code starts here, and an agent does it without being asked.

1. **Write the design before the code** ([design.md](design.md)), scaled to the change: the tree, the
   interfaces, the failure model, the test plan. Approved before any body is written; then a walking skeleton.
2. **Name it precisely**: layered, each layer hides the one below, the tree shows the layers, one component per
   file (core rule 18). "Clean code" is not a specification.
3. **Make the build enforce it**: one build unit per layer with its own include or import root; an upward
   dependency fails the build.
4. **Check the vocabulary**: a deny list per layer — no `socket` or `listen` under `http/` — run with the tests.
5. **Copy the exemplar**: [`examples/kv-cpp`](../examples/kv-cpp/ARCHITECTURE.md) and
   [`examples/kv-go`](../examples/kv-go/ARCHITECTURE.md) are laid out the way these rules ask —
   layers as build units with their own include or import roots, pure core, I/O in one place, table-driven
   tests, lint in the build. Agents imitate what is around them.
6. **Review the tree alone**: the reviewer sees only folder and file names and must state the layers and their
   direction. If it cannot, the structure failed, whatever the code looks like.

## Failure modes specific to code

- **Green-washing** — tests edited until they pass. Review the test diff on its own.
- **Rule bloat** — wrappers and layers around four-line functions. Ask what each abstraction buys *here*.
- **Structure drift** — each change is fine, the tree is not. Re-run the tree review (step 6) on every change
  that adds a file.

