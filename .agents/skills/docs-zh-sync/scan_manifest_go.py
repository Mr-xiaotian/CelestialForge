#!/usr/bin/env python3
"""扫描 Go 代码与 docs/zh-CN 镜像文档，生成 docs-zh-sync 的对照清单（manifest）。

通用脚本 ``~/.agents/skills/docs-zh-sync/scan_manifest.py`` 只识别
``.py/.ts/.html/.css``，本项目是 Go 工程，因此保留同样的分类与重命名候选
逻辑，只把代码后缀换成 ``.go``。

默认配对（可用 ``--pairs`` 覆盖）：

    pkg:docs/zh-CN/pkg  cmd:docs/zh-CN/cmd  bench:docs/zh-CN/bench

即 ``pkg/file/api.go`` <-> ``docs/zh-CN/pkg/file/api.md``。

用法::

    uv run python .agents/skills/docs-zh-sync/scan_manifest_go.py --output temp/manifest.md

    # 指定配对 / 输出 JSON
    uv run python .agents/skills/docs-zh-sync/scan_manifest_go.py \\
        --pairs pkg:pkg cmd:cmd --format json
"""

from __future__ import annotations

import argparse
import json
import sys
from dataclasses import dataclass, field
from difflib import SequenceMatcher
from pathlib import Path
from typing import Iterable

CODE_EXTS = {".go"}
DOC_EXTS = {".md"}
EXCLUDE_DIR_NAMES = {".git", "vendor", "bin", "temp", "logs", "lifecycles"}
SUFFIX_MAP = {".go": ".md"}
OVERVIEW_DOC_NAMES = {"readme.md"}
DEFAULT_RENAME_THRESHOLD = 0.5
DEFAULT_PAIRS = (
    "pkg:docs/zh-CN/pkg",
    "cmd:docs/zh-CN/cmd",
    "bench:docs/zh-CN/bench",
)


def code_to_doc(code: Path, code_root: Path, doc_root: Path) -> Path:
    rel = code.relative_to(code_root)
    return doc_root / rel.with_suffix(SUFFIX_MAP[rel.suffix])


def doc_to_code(doc: Path, doc_root: Path, code_root: Path) -> Path:
    rel = doc.relative_to(doc_root)
    return code_root / rel.with_suffix(".go")


def scan_files(root: Path, exts: set[str]) -> list[Path]:
    if not root.exists():
        return []
    return [
        p
        for p in sorted(root.rglob("*"))
        if p.is_file()
        and p.suffix in exts
        and not any(part in EXCLUDE_DIR_NAMES for part in p.parts)
    ]


def stem_similarity(a: str, b: str) -> float:
    return SequenceMatcher(None, a.lower(), b.lower()).ratio()


def detect_renames(missing: list[dict], orphans: list[dict], threshold: float) -> list[dict]:
    best: dict[str, dict] = {}
    for m in missing:
        for o in orphans:
            sim = stem_similarity(Path(m["doc"]).stem, Path(o["doc"]).stem)
            if sim < threshold:
                continue
            candidate = {
                "missing_doc": m["doc"],
                "orphan_doc": o["doc"],
                "similarity": round(sim, 3),
                "suggestion": f"疑似重命名：{o['doc']} -> {m['doc']}（相似度 {sim:.2f}）",
            }
            key = o["doc"]
            if key not in best or candidate["similarity"] > best[key]["similarity"]:
                best[key] = candidate
    return sorted(best.values(), key=lambda x: -x["similarity"])


@dataclass
class AreaResult:
    code_dir: str
    doc_dir: str
    exists: list[dict] = field(default_factory=list)
    missing: list[dict] = field(default_factory=list)
    orphans: list[dict] = field(default_factory=list)
    overviews: list[dict] = field(default_factory=list)
    renames: list[dict] = field(default_factory=list)

    def to_dict(self) -> dict:
        return {
            "code_dir": self.code_dir,
            "doc_dir": self.doc_dir,
            "exists": self.exists,
            "missing": self.missing,
            "orphans": self.orphans,
            "overviews": self.overviews,
            "renames": self.renames,
        }


def build_area(code_dir: Path, doc_dir: Path, project_root: Path, threshold: float) -> AreaResult:
    result = AreaResult(
        code_dir=code_dir.relative_to(project_root).as_posix(),
        doc_dir=doc_dir.relative_to(project_root).as_posix(),
    )
    for cf in scan_files(code_dir, CODE_EXTS):
        target = code_to_doc(cf, code_dir, doc_dir)
        item = {"code": cf.relative_to(project_root).as_posix(), "doc": target.relative_to(project_root).as_posix()}
        (result.exists if target.exists() else result.missing).append(item)

    for df in scan_files(doc_dir, DOC_EXTS):
        target = doc_to_code(df, doc_dir, code_dir)
        if target.exists():
            continue
        item = {"doc": df.relative_to(project_root).as_posix(), "code_candidate": target.relative_to(project_root).as_posix()}
        if df.name.lower() in OVERVIEW_DOC_NAMES:
            result.overviews.append({"doc": item["doc"], "note": "总览文档（无 1:1 源码），保留"})
        else:
            result.orphans.append(item)

    result.renames = detect_renames(result.missing, result.orphans, threshold)
    return result


def render_markdown(areas: list[AreaResult]) -> str:
    parts: list[str] = []
    for area in areas:
        parts.append(f"\n## 区域: {area.code_dir} -> {area.doc_dir}\n")

        parts.append("\n### 有代码且有文档（审计内容一致性）\n")
        parts.append("| # | 代码文件 | 文档文件 |\n|---|---------|---------|\n")
        if area.exists:
            for i, item in enumerate(area.exists, 1):
                parts.append(f"| {i} | `{item['code']}` | `{item['doc']}` |\n")
        else:
            parts.append("| - | - | 无 |\n")

        parts.append("\n### 有代码但无文档（需新建）\n")
        parts.append("| # | 代码文件 | 目标文档 |\n|---|---------|---------|\n")
        if area.missing:
            for i, item in enumerate(area.missing, 1):
                parts.append(f"| {i} | `{item['code']}` | `{item['doc']}` |\n")
        else:
            parts.append("| - | - | 无 |\n")

        parts.append("\n### 孤立文档（需移动/删除）\n")
        parts.append("| # | 当前文档 | 源码实际位置 | 处理建议 |\n|---|---------|-------------|---------|\n")
        rename_by_orphan = {r["orphan_doc"]: r for r in area.renames}
        if area.orphans:
            for i, item in enumerate(area.orphans, 1):
                suggestion = rename_by_orphan.get(item["doc"], {}).get("suggestion", "删除（无对应源码）")
                parts.append(f"| {i} | `{item['doc']}` | `{item['code_candidate']}` | {suggestion} |\n")
        else:
            parts.append("| - | - | - | 无 |\n")

        parts.append("\n### 总览文档（无 1:1 源码，保留，勿删）\n")
        parts.append("| # | 文档文件 | 说明 |\n|---|---------|------|\n")
        if area.overviews:
            for i, item in enumerate(area.overviews, 1):
                parts.append(f"| {i} | `{item['doc']}` | {item['note']} |\n")
        else:
            parts.append("| - | - | 无 |\n")

    return "".join(parts)


def parse_pairs(raw_pairs: Iterable[str], project_root: Path) -> list[tuple[Path, Path]]:
    pairs = []
    for raw in raw_pairs:
        if ":" not in raw:
            raise SystemExit(f"--pairs 参数格式错误：{raw!r} 应为 code_dir:doc_dir")
        code_str, doc_str = raw.split(":", 1)
        pairs.append((project_root / code_str, project_root / doc_str))
    return pairs


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="生成 Go 代码 -> docs/zh-CN 镜像清单")
    parser.add_argument("--project-root", type=Path, default=Path.cwd())
    parser.add_argument("--pairs", nargs="+", default=list(DEFAULT_PAIRS), help="code_dir:doc_dir，默认 pkg cmd bench")
    parser.add_argument("--format", choices=("markdown", "json"), default="markdown")
    parser.add_argument("--rename-threshold", type=float, default=DEFAULT_RENAME_THRESHOLD)
    parser.add_argument("--output", type=Path, default=None, help="写入文件（强制 UTF-8），默认 stdout")
    args = parser.parse_args(argv)

    root = args.project_root.resolve()
    pairs = parse_pairs(args.pairs, root)
    for code_dir, doc_dir in pairs:
        if not code_dir.exists():
            sys.stderr.write(f"[scan_manifest_go] WARNING: code dir not found: {code_dir}\n")
        if not doc_dir.exists():
            sys.stderr.write(f"[scan_manifest_go] WARNING: doc dir not found: {doc_dir}\n")

    areas = [build_area(c, d, root, args.rename_threshold) for c, d in pairs]
    if args.format == "json":
        text = json.dumps({"areas": [a.to_dict() for a in areas]}, indent=2, ensure_ascii=False) + "\n"
    else:
        text = render_markdown(areas)

    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(text, encoding="utf-8")
        sys.stderr.write(f"[scan_manifest_go] wrote {args.output} (UTF-8)\n")
    else:
        sys.stdout.write(text)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
