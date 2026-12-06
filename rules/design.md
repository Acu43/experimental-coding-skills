# Design before implementation

The design is written, reviewed and approved before any function body exists; implementation fills it in.
A design is mostly files that compile — a tree, headers or package APIs, build units — plus one short
document, `ARCHITECTURE.md`, for what code cannot say.

## The design, in this order

1. **Purpose and boundary.** What it does, in three sentences. What it talks to — people, other systems,
   files, the network — and what is out of scope.
2. **Design it twice.** Two genuinely different decompositions, a few lines each, and why one wins. The first
   idea is rarely the best one, and the comparison is what makes the choice explainable.
3. **Layers and tree.** The folders and files, one line each: what it provides, which layers it may use, the
   words that belong to it and the words that must not appear in it (core rule 18).
4. **Interfaces.** The public headers or package APIs as real files: declarations, no bodies. Each operation
   carries its contract — requires, guarantees, errors, thread safety (core rules 2, 9). They compile.
5. **Types and invariants.** Which types are values, which own a resource, which are plain records; each
   invariant in one line (core rules 3, 17).
6. **Failure model.** Per layer: what can fail and the named outcome (core rule 14). **Each layer translates
   the failures of the layer below into its own vocabulary** — an HTTP layer reports a bad request or an
   unreachable peer, never an `errno` or a socket error.
7. **Where effects live.** Name the one outer layer that touches files, sockets, the clock and randomness; the
   core computes and returns values (functional core, imperative shell; core rules 12, 18).
8. **Decisions.** Every choice a reader would question, with the alternative and the reason, one line each.
9. **Test plan.** Per layer: what is tested, the properties, and the failure paths (core rule 10).

Approve here. The approval covers the tree, the interfaces and the failure model; bodies are not designed.

## Scale it to the change

A bug fix inside one function needs none of this. A new function in an existing layer needs its contract
(step 4). A new module needs steps 3, 4, 6 and 9. A new library or program needs all nine. The size of the
design follows the blast radius, never a template — and no folder or file exists before it has code.

## From design to code

1. **Walking skeleton first**: the tree, the build units with their layer rules, every interface, and one
   end-to-end call through every layer with a test, bodies stubbed. It builds, the layer checks pass, the test
   runs. Structure is now enforced before there is code to defend.
2. **Then fill the bodies**, one layer at a time from the bottom, each with its tests.
3. **The design changes first.** Implementation that needs a new interface, layer, dependency or failure
   outcome stops, updates the design, and gets that change approved. Code never leads the design.
4. **The design stays true.** If `ARCHITECTURE.md` disagrees with the build graph, one of them is a bug; fix
   it in the same change.

## `ARCHITECTURE.md`

One page, for a reader who has never seen the code: the purpose, a map of the tree with one line per layer,
the invariants that hold across layers, where effects live, and the decisions. It names, it does not explain
code; anything a header already says stays in the header.

## Reviewing a design

- From the tree alone, name the layers and the direction they depend in.
- Each interface: can a caller use it correctly without reading a body?
- Each layer: what does it hide? If nothing, it is a pass-through — remove it (core rule 11, depth).
- Each failure: a named outcome, translated at every boundary it crosses.
- Effects: if more than one layer touches I/O, the design says why.
- The second design: was it real, and is the reason for rejecting it still true?

Based on Parnas, *On the criteria to be used in decomposing systems into modules* (1972); Ousterhout, *A
Philosophy of Software Design* (2018, "design it twice"); Cockburn's walking skeleton; Nygard's architecture
decision records (2011); and the `ARCHITECTURE.md` practice described by Aleksey Kladov (2021).
