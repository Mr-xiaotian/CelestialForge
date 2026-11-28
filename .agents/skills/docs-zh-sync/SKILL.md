---
name: docs-zh-sync
description: "CelestialForge 专属的代码→中文文档同步配置。改动 pkg/、cmd/、bench/ 的 Go 源码后需要审计并更新 docs/zh-CN 镜像文档时使用；提供区域划分、Go 文档审计要点与收尾校验命令。"
---

# docs-zh-sync（CelestialForge 项目配置）

> 本文件是通用框架 `~/.agents/skills/docs-zh-sync/SKILL.md` 的项目特化版本。
> 主 agent 先读通用 `SKILL.md` 获取流程与硬性约束，再读本文件获取区域划分与项目约定。
> 子代理规则见 [`_subagent-base.md`](_subagent-base.md)。

---

## 项目概况

- Go 工程，module `github.com/Mr-xiaotian/CelestialForge`。
- 中文文档镜像到 `docs/zh-CN/`，覆盖 `pkg/`、`cmd/`、`bench/` 三个代码根。
- 仓库没有 `docs/en/`、`docs/ja/`，无需触发 `docs-i18n-sync`；如果将来新增，再补充对应规则。
- 无 `change_log.md` 等历史记录文件。

## 阶段 1：时间确认

取系统 `Today's Date`，格式 `YYYY/MM/DD`，作为本批次所有被修改文档的 `最后更新日期`。

## 阶段 2：扫描

**通用脚本不可直接用**：`~/.agents/skills/docs-zh-sync/scan_manifest.py` 只识别
`.py/.ts/.html/.css`，扫 Go 工程会得到全空的清单。本项目提供等价脚本：

```powershell
uv run python .agents/skills/docs-zh-sync/scan_manifest_go.py --output temp/manifest.md
```

- 默认配对为 `pkg:docs/zh-CN/pkg cmd:docs/zh-CN/cmd bench:docs/zh-CN/bench`，可用 `--pairs` 覆盖。
- 输出四张表：`有代码且有文档` / `有代码但无文档` / `孤立文档` / `总览文档`，含重命名候选提示。
- 新增代码根（如 `internal/`）时：在 `scan_manifest_go.py` 的 `DEFAULT_PAIRS` 与
  `verify_docs.py` 的 `DEFAULT_PAIRS` 各加一行。

将 manifest 中对应区域的行剪贴进各子代理 prompt，不要让子代理自己重新划分范围。

## 阶段 3：子任务划分与委派

| 编号 | 区域 | 代码 | 文档 | 规模 | 备注 |
|:----:|------|------|------|:----:|------|
| A | `pkg/file` | `pkg/file/*.go` | `docs/zh-CN/pkg/file/` | 10 篇 | 重复文件流水线 + hash/info/size/mtime + 4 篇测试 |
| B | `pkg/str` + `pkg/structs` + `pkg/units` | 对应 `*.go` | 对应 `docs/zh-CN/pkg/...` | 6 篇 | 纯工具包，重点校准示例输出 |
| C | `cmd` + `bench` | `cmd/*/main.go`、`bench/*.go` | `docs/zh-CN/cmd/`、`docs/zh-CN/bench/` | 3 篇 | CLI flag、调试入口、基准运行方式 |
| D | 孤立文档清理 | — | 无源码的 `docs/zh-CN/**` | — | 主 agent 直接删除，不委派 |

拆分原则：

- 单区域超过约 12 篇时再拆（例如 `pkg/file` 继续按 `api/duplicate/hash` 与 `info/size/mtime` 拆）。
- 新目录按上表追加一行，保持“代码根 → 文档根”一一对应。
- 删除文档属于机械操作，主 agent 执行并写入汇总，避免子代理误删。

### 子代理必读文件（按顺序）

1. `~/.agents/skills/docs-zh-sync/_subagent-base.md`
2. `~/.agents/skills/docs-zh-sync/_subagent-audit.md`
3. `~/.agents/skills/docs-zh-sync/_subagent-writing.md`
4. `.agents/skills/docs-zh-sync/_subagent-base.md`（本项目路径映射与 Go 约定）

### 委派消息必须包含

- 区域编号/名称、当前日期、该区域的 manifest 表格（含孤立文档）。
- 必读文件绝对路径。
- 该区域源码与文档的完整清单（代码路径 + 文档路径成对给出）。
- 区域审计要点（见下节），越具体越好。
- 约束：不改源码、不改区域外文档、不跑 `go test`、H1/日期格式。

> 若 `~/.agents/skills/docs-zh-sync/` 下的通用文件不可用，把通用规则与本文件
> 「区域审计要点」直接内联进委派消息，并让子代理改读本目录的 `_subagent-base.md`。

### 区域审计要点（委派时剪贴对应段落）

**A：`pkg/file`**

- `duplicate.go`：三级过滤（大小 → 4KB 快照 SHA1 → 完整 SHA1）；`grow.NewSinglePlot` +
  `WithTenders` + `AddWatcher(NewPrintWatcher(...))` + `Run(inputs, "INFO")` + `Harvest`；
  `harvestStatusMap` 的 `ripen`/`wither`/未完成状态与全部错误文案；`DuplicateReport` 空输入打印
  `No identical items found.` 并返回 `""`、按 `Size×份数` 降序、`Total size` 含每组首份。
- `hash.go`：`HashType` 三常量；完整哈希 1MB 缓冲；快照哈希 4KB；目录哈希按
  `D:name:hash`/`F:name:hash` 组合、目录优先+名称排序、`[EMPTY]`/`[MISSING]`、排除项返回空串、
  `excludeDirs` 大小写敏感而 `excludeExts` 不敏感；快照函数的错误文案是英文。
- `info.go`：只填 `Size`/`Mtime`；`os.Stat` 预检把任何错误包装成 `目录不存在: ...`；回调出错是
  **中断遍历**而非跳过；`d.Info()` 错误被忽略。
- `size.go`/`mtime.go`：错误文案 `无法获取文件信息: <err>` 与 `路径是目录而非文件: <path>`；
  目录统计只处理非目录条目，出错时返回“部分结果 + 错误”。
- 4 篇测试文档：逐用例列出路径、期望值与断言；说明 `testdata/` 被 gitignore、当前无法运行。

**B：`pkg/str` / `pkg/structs` / `pkg/units`**

- `FormatTable`：列宽用 `len()`（UTF-8 字节），`%-*s` 按 rune 补齐，分隔线按字节重复 → 中文/emoji
  错位；每行以 `\n` 结尾、末列补空格；多余单元格被丢弃但留下分隔空格。
- `SymmetricMap`：`Set` 先查自配对、再判幂等（不区分方向）、重绑同时解绑两端；`Get` 双向；
  `Keys`/`Values`/`Items`/`String` 顺序随机且 `Keys`/`Values` 不能按下标配对；非并发安全。
- `HumanBytes`：`String()` 从 TB 到 B 整数分解、`<=0` → `0B`；`ParseHumanBytes` 数字与单位间
  **不能有空格**、负数符号被忽略、小数向零截断、`Div/Mod(0)` panic。
- `HumanTime`：`String() == Format(2, false)`；整单位不输出秒部分（`3600` → `1h`）；`showZero`
  只补中间单位；不做跨单位进位（`59.999` → `60.00s`）；负数加 `-`。
- 测试文档：列出用例与覆盖缺口（如 `time_test.go` 的 `wantErr` 从未使用）。

**C：`cmd` / `bench`**

- `cmd/duplicate`：真实 flag 仅 `-scan-path`（默认 `""`，必须显式传）、`-output-path`
  （默认 `duplicate_report.txt`）、`-num-tends`（默认 4）；错误只打印不走非零退出码；输出文件
  每次覆盖；无重复时仍生成 0 字节文件。
- `cmd/debug`：无 flag，`main()` 通过注释切换调试函数；逐个说明硬编码路径与丢弃的错误；
  `debug_hash()` 的 `err` 二次赋值覆盖问题；`debug_bytes()` 的输出以实现为准，不要照抄源码行内注释。
- `bench/bench_hash_test.go`：`BenchmarkFileHash` 为 4 档大小 × 3 算法子基准、`b.SetBytes`；
  `BenchmarkHashComparison` 固定 10MB；临时目录与清理；常用 `go test -bench` 命令。

## 阶段 4：收尾校验（主 agent 必须执行）

1. **重跑清单**：

   ```powershell
   uv run python .agents/skills/docs-zh-sync/scan_manifest_go.py --output temp/manifest.md
   ```

   确认 `有代码但无文档` 与 `孤立文档` 均为空（`docs/zh-CN` 下不应存在无源码的镜像文档）。

2. **H1 / 日期 / 断链校验**：

   ```powershell
   uv run python .agents/skills/docs-zh-sync/verify_docs.py
   ```

   任一问题都会以非零退出码结束。脚本会忽略代码块内容，不会把 Go 泛型签名误判为链接。

3. **全局旧名残留扫描**：汇总各子代理报告的 `### 旧名集合`，用 `rg` 在**整个 `docs/zh-CN/`**
   搜索（不要用 PowerShell `Get-Content` + 正则匹配中文，Windows PowerShell 5.1 默认按 ANSI
   解码 UTF-8 无 BOM 文件，中文会乱码）：

   ```powershell
   rg -n "旧符号|旧标题|旧路径" docs/zh-CN
   ```

4. **迁移痕迹扫描**：确认没有文档再引用已迁出的包（`pkg/grow`、`pkg/funnel` 等）或已被删除的
   文档路径；外部模块只以 `github.com/Mr-xiaotian/CelestialGrow/...` 形式出现。

5. 校验结果（manifest 摘要、verify 输出、grep 命中）写入最终汇总。

## 已知踩坑（本项目历史经验）

| # | 现象 | 处理 |
|---|------|------|
| 1 | 通用 `scan_manifest.py` 对 Go 工程输出全空 | 使用本项目 `scan_manifest_go.py` |
| 2 | 早期文档 H1 全部是 `# file.Api`、`# units.bytes`、`# cmd/debug.main` | 全量纠正为源码路径，并同步刷新日期 |
| 3 | 源码行内注释可能是旧实现的残留（`cmd/debug` 的 `debug_bytes`） | 文档以实现为准，示例输出重新计算 |
| 4 | `pkg/file` 的测试依赖被 gitignore 的 `testdata/` | 测试文档写明数据要求；不要声称测试通过 |
| 5 | `pkg/grow`、`pkg/funnel` 源码迁到 `CelestialGrow` | 对应文档整目录删除，文档中只保留调用方视角 |
| 6 | `str.FormatTable` 按字节宽度对齐 | 示例中避免中英混排，并在注意事项中说明 |

## 排除项

- `docs/en/`、`docs/ja/`（当前不存在）。
- `testdata/`、`bin/`、`temp/`、`logs/`、`lifecycles/`。
- Go 源码与测试：本流程只改文档。若审计中发现代码问题（如 `d.Info()` 错误被忽略），写入汇总的
  “仍待确认的歧义点”，不在本流程内修改。
