# Subagent Base Rules（CelestialForge 项目专属）

> 本文件补充通用 `~/.agents/skills/docs-i18n-sync/_subagent-base.md`，只写本项目特化内容。
> 开始工作前仍须先读通用文件（翻译规则、操作类型、报告格式）。

---

## 项目信息

- Go 工程，module `github.com/Mr-xiaotian/CelestialForge`（Go 1.25）。
- 外部依赖 `github.com/Mr-xiaotian/CelestialGrow`（`go.mod` 中 `replace => ../CelestialGrow`）**不在本仓库**，`pkg/grow`、`pkg/funnel` 没有本地源码。
- 语言根：`docs/zh-CN/`（源） → `docs/en/`、`docs/ja/`（译文）。

## 路径映射

| 源 | en | ja |
|----|----|----|
| `docs/zh-CN/pkg/<pkg>/<file>.md` | `docs/en/pkg/<pkg>/<file>.md` | `docs/ja/pkg/<pkg>/<file>.md` |
| `docs/zh-CN/cmd/<name>/main.md` | `docs/en/cmd/<name>/main.md` | `docs/ja/cmd/<name>/main.md` |
| `docs/zh-CN/bench/<file>_test.md` | `docs/en/bench/<file>_test.md` | `docs/ja/bench/<file>_test.md` |

只做 1:1 镜像，不聚合、不改名、不新增源文没有的文件。

## 头部格式（强制）

```md
# pkg/file/hash.go            ← H1 三种语言完全一致，逐字镜像源码路径

> 📅 Last Updated: 2026/11/17      （ja: > 📅 最終更新日: 2026/11/17）

> Source file: `pkg/file/hash.go`   （ja: > ソースファイル: `pkg/file/hash.go`）
```

- 日期值**逐字取自 zh-CN**，不要用当天日期。
- 反引号内路径不改写、不本地化。

## 术语表（保持跨文件一致）

| 中文 | en | ja |
|------|----|----|
| 重复文件 / 去重 | duplicate files / deduplication | 重複ファイル / 重複排除 |
| 哈希 | hash | ハッシュ |
| 快照哈希 | snapshot hash | スナップショットハッシュ |
| 候选集 | candidate set | 候補集合 |
| 遍历 | traversal | 走査 |
| 并/并行 | in parallel | 並列 |
| 收割 / 收成结果 | harvest / harvest result | 収穫 / 収穫結果 |
| 任务 | task | タスク |
| 未完成状态 | incomplete status | 未完了状態 |
| 字节 | byte | バイト |
| 单位 | unit | 単位 |
| 时间长度 | duration | 期間 |
| 列宽 / 宽度 | column width / width | 列幅 / 幅 |
| 断言 | assertion | アサーション |
| 测试用例 | test case | テストケース |
| 错误文案 | error message | エラーメッセージ |

首次出现时可在译文后附原文，如 "duplicate files (重复文件)"、"重複ファイル（重复文件）"，同一文件内不重复附注。

## 代码与文案策略

### 代码块（```go / ```bash / ```powershell / ```mermaid）

- 结构、标识符、缩进、示例输出、行内注释**全部原样保留**，与 zh-CN 逐字节相同。
- 例外只有 Mermaid 的面向读者文本：节点标签、连线标签、`subgraph` 标题翻译；节点 ID、`-->`、`<br/>`、关键字不动。
- `是/否` 连线标签：en `Yes/No`，ja `はい/いいえ`。

### 内联代码（`...`）分两类

| 类别 | 判定 | 处理 |
|------|------|------|
| **真实文案 / 示例输入** | 能在 `pkg/**/*.go`、`cmd/**/*.go`、`bench/**/*.go` 中搜到，或本身是用于演示的中文（如 `str.FormatTable` 的 `名称` 示例） | **逐字保留**，不翻译 |
| **说明性占位符** | 源码中不存在的伪代码/格式说明，如 `Size × 份数`、`<系数><单位>`、`map[路径]FileInfo`、`BenchmarkFileHash/<大小>/<算法>` | **本地化**，保留尖括号与结构：`Size × count`、`<coefficient><unit>`、`map[path]FileInfo` |

- 真实错误文案示例（保留原文）：`目录不存在: <err>`、`无法获取文件信息: <err>`、`处理文件失败 "<path>": <WitherMessage>`、`不支持的哈希类型: <type>`。
- 判定拿不准时按「保留原文」处理，并在报告 `⚠️` 中列出，交主 agent 决定。
- 存量译文若残留「说明性占位符」中文，**下次触碰该文件时顺带修正**，不做专项批量重译。

## 内容校准（本项目易错点）

- `units.HumanBytes` / `units.HumanTime` / `str.FormatTable` 的示例输出必须按实现推算，不要照抄旧文档或源码行内注释；译文与 zh-CN 数值逐一致。
- `grow` 只写调用方视角：`NewSinglePlot`、`WithTenders`、`AddWatcher`、`NewPrintWatcher`、`Run`、`Harvest`，不为外部包建文档或链接。
- `pkg/file` 测试依赖被 gitignore 的 `testdata/`，文档写明数据要求，**不得声称测试通过**；译文同样不得改写这一结论。
- 表格单元格、列对齐、标题层级与 zh-CN 一一对应，不合并行、不省略列。

## 禁止事项

- 不修改 `docs/zh-CN/` 任何文件。
- 不改 `pkg/`、`cmd/`、`bench/` 下的 Go 源码。
- 不运行 `go test` / 基准 / 任何写盘命令来"验证文档"。
- 不新增 zh-CN 没有的章节、提示框或"译者注"。
- 不同语言之间不互相参照（en 与 ja 独立翻译，均以 zh-CN 为准）。

## 输出

严格按通用 `_subagent-base.md` 的报告格式；`⚠️ 发现的问题` 必须列出：

- 被跳过翻译的中文内联代码（附文件与位置）；
- 判定为「说明性占位符」并已本地化的位置；
- zh-CN 疑似错误或与实现不符之处（只报告，不改源文）。
