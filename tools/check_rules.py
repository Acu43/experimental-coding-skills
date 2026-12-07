#!/usr/bin/env python3
"""Consistency checks for the rule library.

Checks, in order:
  numbering  every numbered rule list runs 1..n with no gap or repeat
  tables     every markdown table row has the header's column count
  links      every relative file link and in-page anchor resolves
  coverage   every core rule has a landing in each language guide, marked inline next to the
             section that implements it (<!-- core:7 -->), or is marked <!-- core-only:11 reason -->
             in core.md

Exit status is 0 only if every check passes. Run from anywhere:
  python3 -I tools/check_rules.py [--root DIR]
"""

import re
import sys
from pathlib import Path

RULE_LINE = re.compile(r"^(?:## )?(\d+)\. ")
HEADING = re.compile(r"^#{1,6} +(.*?)\s*$")
LINK = re.compile(r"\]\((?!https?:|mailto:)([^)#]*)(#[^)]*)?\)")
CODE_FENCE = re.compile(r"^```")

def docs(root: Path) -> list[Path]:
    """Every markdown file that ships: the root entry points, the rules and the skill folders."""
    return sorted(p for p in root.glob("*.md")) + sorted(root.glob("rules/*.md")) + sorted(
        p for folder in ("workflow", "review", "claude") for p in root.glob(f"{folder}/**/*.md"))

def strip_code(lines: list[str]) -> list[str]:
    """Blank out fenced code blocks so their contents are never parsed as markdown."""
    out, inside = [], False
    for line in lines:
        if CODE_FENCE.match(line):
            inside = not inside
            out.append("")
        else:
            out.append("" if inside else line)
    return out

def slug(text: str) -> str:
    text = re.sub(r"[`*_]", "", text).strip().lower()
    return re.sub(r"[^a-z0-9]+", "-", text).strip("-")

def check_numbering(label: str, lines: list[str]) -> list[str]:
    bad, run = [], []
    for lineno, line in enumerate(lines, 1):
        m = RULE_LINE.match(line)
        if m:
            run.append((lineno, int(m.group(1))))
        elif line.strip() == "" or line.startswith(("   ", "\t", "-", "|", ">")):
            continue  # a blank line or an indented continuation does not end a list
        elif run:
            bad += verdict(label, run)
            run = []
    return bad + verdict(label, run)

def verdict(label: str, run: list[tuple[int, int]]) -> list[str]:
    if len(run) < 2:
        return []
    got = [n for _, n in run]
    want = list(range(got[0], got[0] + len(got)))
    if got == want and got[0] == 1:
        return []
    return [f"{label}:{run[0][0]}: numbered list is {got}, expected 1..{len(got)}"]

def check_tables(label: str, lines: list[str]) -> list[str]:
    bad, width, start = [], None, 0
    for lineno, line in enumerate(lines, 1):
        if line.startswith("|"):
            # a pipe inside backticks is content, not a column separator
            cols = re.sub(r"`[^`]*`", "", line).count("|")
            if width is None:
                width, start = cols, lineno
            elif cols != width:
                bad.append(f"{label}:{lineno}: table row has {cols} separators, header (line {start}) has {width}")
        else:
            width = None
    return bad

def check_links(label: str, path: Path, lines: list[str], root: Path) -> list[str]:
    anchors = {slug(m.group(1)) for line in lines if (m := HEADING.match(line))}
    bad = []
    for lineno, line in enumerate(lines, 1):
        # inline code can look like a link: `errors.AsType[*T](err)` is not one
        for target, anchor in LINK.findall(re.sub(r"`[^`]*`", "", line)):
            if target:
                # relative to the file that holds the link, not to the repo root
                resolved = (path.parent / target).resolve()
                if not resolved.exists():
                    bad.append(f"{label}:{lineno}: link target {target!r} does not exist")
                elif root.resolve() not in resolved.parents:
                    bad.append(f"{label}:{lineno}: link target {target!r} leaves the repository")
            if anchor and not target and anchor[1:] not in anchors:
                bad.append(f"{label}:{lineno}: anchor {anchor!r} matches no heading")
    return bad

def check_coverage(root: Path) -> list[str]:
    """Every core rule must land in every guide, or be marked core-only where it is defined.

    The landings are marked inline, next to the content they mark (`<!-- core:7 -->`), so renaming a
    heading cannot silently break the mapping the way a separate table of anchors can.
    """
    core = root / "rules" / "core.md"
    guides = sorted(p for p in root.glob("rules/*.md") if p.name not in ("core.md", "agents.md", "design.md", "contrasts.md", "review.md"))
    if not core.exists() or not guides:
        return [f"{core} and at least one guide beside it are required"]
    text = core.read_text(encoding="utf-8")
    rules = {int(m.group(1)) for m in re.finditer(r"^## (\d+)\. ", text, re.M)}
    exempt = {int(m.group(1)) for m in re.finditer(r"<!-- core-only:(\d+)\b", text)}
    bad = [f"rules/core.md: rule {n} is marked core-only but no such rule exists"
           for n in sorted(exempt - rules)]
    for guide in guides:
        marked = {int(n) for m in re.finditer(r"<!-- core:([\d,]+) -->", guide.read_text(encoding="utf-8"))
                  for n in m.group(1).split(",")}
        for n in sorted(rules - exempt - marked):
            bad.append(f"rules/{guide.name}: core rule {n} has no landing (mark its section <!-- core:{n} -->)")
        for n in sorted(marked - rules):
            bad.append(f"rules/{guide.name}: marked <!-- core:{n} --> but core.md has no rule {n}")
    return bad

def main(argv: list[str]) -> int:
    root = Path(argv[argv.index("--root") + 1]) if "--root" in argv else Path(__file__).resolve().parent.parent
    failures: dict[str, list[str]] = {"numbering": [], "tables": [], "links": [], "coverage": []}
    for path in docs(root):
        label = path.relative_to(root).as_posix()
        lines = strip_code(path.read_text(encoding="utf-8").splitlines())
        failures["numbering"] += check_numbering(label, lines)
        failures["tables"] += check_tables(label, lines)
        failures["links"] += check_links(label, path, lines, root)
    failures["coverage"] += check_coverage(root)

    total = 0
    for name, problems in failures.items():
        print(f"{'FAIL' if problems else 'PASS'}  {name} ({len(problems)} problem(s))")
        for problem in problems:
            print(f"        {problem}")
        total += len(problems)
    print(f"\n{len(docs(root))} document(s) checked, {total} problem(s).")
    return 1 if total else 0

if __name__ == "__main__":
    sys.exit(main(sys.argv))
