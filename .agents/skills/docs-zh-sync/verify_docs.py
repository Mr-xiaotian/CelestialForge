#!/usr/bin/env python3
"""docs-zh-sync 收尾校验：清单一致性、H1、日期行、相对链接。

覆盖 ``scan_manifest_go.py`` 默认的三个区域（pkg / cmd / bench），检查项：

1. 每个 ``*.go`` 都有镜像 ``docs/zh-CN/*.md``；
2. ``docs/zh-CN`` 下没有孤立镜像文档（``README.md`` 除外）；
3. 每个镜像文档首行 H1 严格等于源码相对项目根路径；
4. 前 5 行内存在 ``> 📅 最后更新日期: YYYY/MM/DD``；
5. 相对链接指向的文件存在（忽略代码块内的文字）。

用法::

    uv run python .agents/skills/docs-zh-sync/verify_docs.py

发现任何问题都会以非零退出码结束，便于接入 CI 或手动校验。
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

DEFAULT_PAIRS = (("pkg", "pkg"), ("cmd", "cmd"), ("bench", "bench"))
DOCS_ROOT = Path("docs/zh-CN")
DATE_RE = re.compile(r"^> 📅 最后更新日期: \d{4}/\d{2}/\d{2}$")
LINK_RE = re.compile(r"\]\(([^)]+)\)")
INLINE_CODE_RE = re.compile(r"`[^`]*`")


def scan_code(root: Path, rel: Path) -> list[Path]:
    base = root / rel
    if not base.exists():
        return []
    return sorted(p for p in base.rglob("*.go") if p.is_file())


def scan_docs(doc_dir: Path) -> list[Path]:
    if not doc_dir.exists():
        return []
    return sorted(p for p in doc_dir.rglob("*.md") if p.is_file())


def strip_code_blocks(lines: list[str]) -> list[str]:
    """去掉 ``` 围栏内的行与行内代码，避免把 Go 签名里的 `](...)` 当成链接。"""
    out: list[str] = []
    in_fence = False
    for line in lines:
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
            continue
        if not in_fence:
            out.append(INLINE_CODE_RE.sub("", line))
    return out


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="docs-zh-sync 收尾校验（Go 项目）")
    parser.add_argument("--project-root", type=Path, default=Path("."))
    args = parser.parse_args(argv)
    root = args.project_root.resolve()
    problems: list[str] = []

    for code_rel, doc_rel in DEFAULT_PAIRS:
        doc_dir = root / DOCS_ROOT / doc_rel
        code_files = scan_code(root, Path(code_rel))
        expected = {
            (DOCS_ROOT / doc_rel / p.relative_to(root / code_rel)).with_suffix(".md").as_posix()
            for p in code_files
        }
        actual = {p.relative_to(root).as_posix() for p in scan_docs(doc_dir)}

        for missing in sorted(expected - actual):
            problems.append(f"[missing-doc] {missing}")
        for orphan in sorted(actual - expected):
            if Path(orphan).name.lower() == "readme.md":
                continue
            problems.append(f"[orphan-doc] {orphan}")

        for doc in sorted(scan_docs(doc_dir)):
            rel = doc.relative_to(root).as_posix()
            source = rel[len(str(DOCS_ROOT)) + 1 : -3] + ".go"
            lines = doc.read_text(encoding="utf-8").splitlines()
            if not lines:
                problems.append(f"[empty-doc] {rel}")
                continue
            expected_h1 = f"# {source}"
            if lines[0] != expected_h1:
                problems.append(f"[h1] {rel}: first line is {lines[0]!r}, expected {expected_h1!r}")
            if not any(DATE_RE.match(line) for line in lines[:5]):
                problems.append(f"[date] {rel}: missing '> 📅 最后更新日期: YYYY/MM/DD' in first 5 lines")

            for line in strip_code_blocks(lines):
                for target in LINK_RE.findall(line):
                    target = target.split("#")[0]
                    if not target or target.startswith(("http://", "https://", "mailto:")):
                        continue
                    if not (doc.parent / target).resolve().exists():
                        problems.append(f"[broken-link] {rel} -> {target}")

    if problems:
        print("\n".join(problems))
        print(f"\n{len(problems)} problem(s) found", file=sys.stderr)
        return 1

    print("docs/zh-CN OK: manifest, H1, date lines and relative links are consistent")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
