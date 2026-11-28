---
name: docs-i18n-sync
description: "CelestialForge 专属的 docs/zh-CN → docs/en、docs/ja 翻译同步配置。zh-CN 文档更新后需要跟进英文/日文译文时使用；提供路径映射、术语表、委派策略与已知踩坑。"
---

# docs-i18n-sync（CelestialForge 项目配置）

> 本文件是通用框架 `~/.agents/skills/docs-i18n-sync/SKILL.md` 的项目特化版本。
> 主 agent 先读通用 `SKILL.md` 获取流程，再读本文件获取本项目参数与约定。
> 子代理规则见 [`_subagent-base.md`](_subagent-base.md)。

---

## 同步参数

| 项 | 值 |
|----|----|
| 源语言（唯一事实来源） | `docs/zh-CN/`（中文，**只读**） |
| 目标语言 | `docs/en/`（English）、`docs/ja/`（日本語） |
| 根文件映射 | 无（本仓库没有 `README.md`，不加 `--root-file`） |
| 当前规模 | 19 个 md，en/ja 各 19 个镜像文件 |

```powershell
# 阶段 1：差异清单（务必用 --output 落盘，避免 PowerShell 重定向写成 UTF-16）
$env:PYTHONIOENCODING="utf-8"
uv run python $HOME/.agents/skills/docs-i18n-sync/scan_i18n_diff.py --project-root . --source docs/zh-CN --targets en:docs/en ja:docs/ja --batch-size 20 --output temp/i18n-manifest.md

# 阶段 4：结构校验（退出码非 0 即失败）
uv run python $HOME/.agents/skills/docs-i18n-sync/validate_i18n_sync.py --project-root . --source docs/zh-CN --targets en:docs/en ja:docs/ja
```

## 路径映射

严格 1:1 镜像，只替换语言根目录：

```
docs/zh-CN/pkg/file/hash.md  →  docs/en/pkg/file/hash.md
                             →  docs/ja/pkg/file/hash.md
```

- 目录树分三类代码根：`pkg/`、`cmd/`、`bench/`；新增代码根时无需改配置，脚本自动镜像。
- 文档 H1 是源码相对路径（如 `# pkg/file/hash.go`），**三种语言完全一致**，不翻译。
- `docs/zh-CN/README.md` 等总览文档当前不存在；若将来新增无源码的总览文档，按常规标题翻译。

## 委派策略

| 该语言待处理文件数 | 策略 |
|---|---|
| ≤ 20（当前 19） | 单代理处理该语言，en / ja 并行委派 |
| 21–60 | 按 `pkg/file`、`pkg/{str,structs,units}`、`cmd`+`bench` 三分 |
| > 60 | 再按子目录拆分，每批 ≤ 25 |

en 与 ja 天然独立，始终同一波并行；`SKIP` 文件不进 prompt。

## 已知踩坑

| # | 现象 | 处理 |
|---|------|------|
| 1 | PowerShell `>` 重定向把 manifest 写成 UTF-16/BOM | 一律 `--output`，读取用 `-Encoding utf8` 或 read 工具 |
| 2 | 控制台中文乱码（`Ŀ¼`） | 先设 `$env:PYTHONIOENCODING="utf-8"` |
| 3 | `rg` 不在 PATH | 用内置 grep 工具或 python 检索，不要写 `rg -n` |
| 4 | 源码错误文案中英混用（`打开文件失败: %w` 与 `open file failed: %w`） | 文档与译文都按源码原样记录，**不统一翻译** |
| 5 | H1 曾被写成 `# file.Api`、`# cmd/debug.main` | 译文必须逐字镜像源码路径，校验脚本会拦 |
| 6 | 代码块内中文注释/示例输出 | 按通用规则保留原文，不纳入 CJK 残留检查口径 |

## 排除项

- `docs/zh-CN/` 只读，不写。
- `testdata/`、`bin/`、`temp/`、`logs/`、`lifecycles/`（均被 `.gitignore` 忽略）。
- `.agents/`：技能配置，不参与镜像，校验脚本也不扫描。
- 非 `.md` 文件（图片、二进制）。
- 代码 → `docs/zh-CN` 的同步属另一条链路，不在本流程内。

## 与其余技能的关系

- 本技能只消费 `docs/zh-CN/` 的现状；中文文档的增删改由 `docs-zh-sync` 负责。
- 若 `docs/zh-CN` 的 H1/结构规则变化，本目录 `_subagent-base.md` 的「头部格式」需同步更新。
