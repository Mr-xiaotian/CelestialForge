# Subagent Base Rules（CelestialForge 项目专属）

> 本文件补充通用规则（`~/.agents/skills/docs-zh-sync/_subagent-base.md`），只写本项目特化内容。
> 开始工作前仍需按顺序阅读通用 `_subagent-base.md`、`_subagent-audit.md`、`_subagent-writing.md`。

---

## 项目信息

- Go 工程，module 为 `github.com/Mr-xiaotian/CelestialForge`（Go 1.25）。
- 外部依赖 `github.com/Mr-xiaotian/CelestialGrow`（`go.mod` 中 `replace => ../CelestialGrow`）**不在本仓库**，其 `pkg/grow`、`pkg/funnel` 等实现没有本地源码。
- 中文文档根目录：`docs/zh-CN/`。仓库当前没有 `docs/en/`、`docs/ja/`。

## 路径映射

| 代码 | 文档 |
|------|------|
| `pkg/<pkg>/<file>.go` | `docs/zh-CN/pkg/<pkg>/<file>.md` |
| `cmd/<name>/main.go` | `docs/zh-CN/cmd/<name>/main.md` |
| `bench/<file>_test.go` | `docs/zh-CN/bench/<file>_test.md` |

- 只做 1:1 镜像，不按“目录/模块”聚合。
- 无 1:1 源码的总览文档（`README.md` 等）保留人类可读 H1，不套用 H1 规则，也不得删除。
- `testdata/`、`bin/`、`temp/`、`logs/`、`lifecycles/` 被 `.gitignore` 忽略，不为其建文档。

## 文档头部格式（强制）

```md
# pkg/file/api.go

> 📅 最后更新日期: YYYY/MM/DD

> 源文件: `pkg/file/api.go`
```

- H1 必须严格等于源码相对**项目根**的路径，正斜杠；禁止 `# file.Api`、`# units.bytes`、`# cmd/debug.main` 这类包名点号写法，也不要加中文副标题。
- `> 源文件:` 行保留（内容与 H1 相同即可），不要塞进代码块。

## Go 文档写作要点

- **示例必须可编译**：导入路径用 module 全路径，例如
  `import "github.com/Mr-xiaotian/CelestialForge/pkg/file"`；示例统一 `package main` + `func main()`。
- **错误文案逐字复制源码**：本项目错误信息中英混用（`打开文件失败: %w` 与 `open file failed: %w` 并存），文档按源码原样记录，不要“统一翻译”或“修正”源码。
- **输出值必须按实现算过**：`units.HumanBytes`（整数分级拼接）、`units.HumanTime`（`Format` 规则）、`str.FormatTable`（按字节宽度）都容易被旧文档/源码行内注释误导；示例注释中的输出要实际推算。
- **`grow` 只写调用方视角**：`pkg/file/duplicate.go` 中的 `grow` 是 `github.com/Mr-xiaotian/CelestialGrow/pkg/api` 的别名。只描述本仓库用到的 `NewSinglePlot`、`WithTenders`、`AddWatcher`、`NewPrintWatcher`、`Run`、`Harvest`，不要为本仓库不存在的包建文档或加链接。
- **测试文档**：`pkg/file` 的测试依赖 `testdata/`（被 gitignore、仓库中不存在），默认 `go test ./pkg/file` 会失败。文档必须写明数据目录与文件要求、给出 `go test ./pkg/... -run <Test>` 的运行方式，**不得声称测试已通过**；`pkg/structs`、`pkg/units` 的测试可直接通过，也无需运行基准。
- **不要运行** `go test`、基准或任何会写盘的命令来“验证文档”；示例用临时模块 `go vet`/编译即可。

## 禁止事项

- 不修改 `pkg/`、`cmd/`、`bench/` 下的 Go 源码与测试数据。
- 不修改 `docs/zh-CN` 下分配区域以外的文档（跨区域链接失效请在报告中指出，由主 agent 统一处理）。
- 不新增“已变更/已废弃”标注；以当前代码为准直接改写。

## 输出

报告格式严格遵循通用 `_subagent-base.md`，并追加 `### 旧名集合`，列出被修正的过期符号名、参数名、flag、路径与数值，供主 agent 做全局残留 grep。
