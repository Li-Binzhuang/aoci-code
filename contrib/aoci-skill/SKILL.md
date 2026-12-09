---
name: aoci
description: "Use when working with the AOCI-CODE repository cognition layer (aoci.txt index, aoci_* MCP tools): init, scan, session contract, rules/overview/attestation, maintain and update_entry authoring, scope/baseline governance, or when the user asks about AOCI behavior, constraints, or troubleshooting."
---

# AOCI-CODE — 仓库认知层

AOCI 在仓库根维护一个**模型撰写、机器校验**的认知索引（`aoci.txt`），每个受管文件/数据库表一条 Entry，用标签 + F/R/A/S 表达职责、关系、契约、非显然约束。它编码的是 AST 拿不到的东西：**为什么这样设计、改的时候会踩什么坑**。

与 CodeGraph 分工：CodeGraph 给结构事实，AOCI 给语义判断。两者不重复。

本地构建：`~/Documents/deepseek-harness/default-workspace/aoci-code`（分支 `feat/local-maintenance`），`make build` 产出 `build/aoci`，安装到 `~/.local/bin/aoci`。skill 源文件在仓库 `contrib/aoci-skill/SKILL.md`；部署副本是 `~/.agents/skills/aoci/SKILL.md`（实体文件拷贝，非软链——2026-12-09 本地 skill 统一收敛到 `~/.agents/skills`，原 `~/.dsh/skills/aoci` 副本已删除）。改完源文件需手动同步部署副本。

## 两种布局

### 1. 仓库内（默认，Legacy 语义）

正式资产写在源仓库根：`aoci.txt`、`aoci.meta.txt`、`aoci.code.txt`、`.aoci/`。

### 2. 外部索引仓库（推荐）

正式资产整体搬到独立目录，源仓库**零写入**：

```bash
aoci init --repo <源仓库> --index-root ~/IdeaProjects/aoci-indices/<项目> --locale zh-CN
aoci index root show  --repo <源仓库>   # 源仓库 / 索引根 / 布局 / 映射文件
aoci index root set   ~/IdeaProjects/aoci-indices/<项目> --repo <源仓库>
aoci index root unset --repo <源仓库>   # 恢复仓库内布局
aoci index root list
```

映射是**机器级**配置，不提交到任何仓库：

- `$AOCI_INDEX_ROOTS_FILE`，否则 `$XDG_CONFIG_HOME/aoci/index-roots.json`，否则 `~/.config/aoci/index-roots.json`
- 形如 `{"version":1,"projects":{"/abs/源仓库":"/abs/索引根"}}`

行为要点：

- 走查、Baseline 路径、Entry 身份仍以**源仓库**为准；只有正式资产落到索引根。
- 源仓库的 `git status` 不再出现任何 AOCI 资产，`git clean -fd` / IDE 清理也删不到索引。
- 索引根可以是一个独立 git 仓库（每个项目一个子目录），这样索引本身被版本化。
- 外部布局下 `init` 不写源仓库的 `AGENTS.md` 与 `.gitattributes`。
- 三种资产文件与 `.aoci/` 的读写全部经 `internal/assetroot` 解析，路径辅助函数（`config.AOCIPaths`、`baseline.Load`、`cognition.Load` 等）调用方式不变。

### 仍然成立的硬约束

- 索引根本身必须是常规目录；`aoci.txt` 等**在索引根内**仍是常规文件（不能是符号链接、不能被子目录化）。
- 索引根 / 源仓库都不能让正式资产被 Git 隐藏：`scan` 会以 `formal_cognition_assets_git_ignored` 中止（外部布局下源仓库不参与该判断，索引仓库参与）。
- `aoci init` 会追加 `<!-- aoci:begin -->…<!-- aoci:end -->` 指令块（仅仓库内布局），写前留 `.backup`。

## MCP 工具

Codex 通过 AOCI mux 连到已有索引。调用时带上当前仓库的 `repo` 参数，仓库名和路由见 `aoci-mux` 技能。

| 工具 | 用途 |
|---|---|
| `aoci_rules` | 取当前会话运行合同（每个 Run 一次） |
| `aoci_overview` | 交付完整 Whole-Index（含 Header/Entry/Challenge） |
| `aoci_header` | 只取 Header/字典 |
| `aoci_get_entries` | 按路径/目录读 Entry |
| `aoci_search` | 关键词/标签检索 Entry |
| `aoci_maintain` | 受管对象稳定后，领取机器签发的维护批次 |
| `aoci_update_entry` | 提交完整 Entry 批次（带 candidate_id / source_sha256 / code_batch_id） |
| `aoci_remove_entry` | 仅限治理返回的孤儿候选 |
| `aoci_report` | 证据不足时登记待办（0.2.0 起只读，不写索引） |

## 会话协议（按 `aoci_rules` 执行，不要在别处自造流程）

1. 每个新 Run：`aoci_rules` 一次 → `aoci_overview` 一次。
2. `continuation_required=true`：原样提交 `next_cursor`，**每块单独一次调用**，不得合并到脚本、不得用 search/entry 补缺块；确认交付后再提交一次 `model-cognition-attestation/v1`，原样回绑 `index_sha256` / `entry_sequence_sha256` / `entry_count`。
3. Host 截断某块：同一 cursor 重取一次并核对 `chunk_sha256`；仍截断才停，建议用户调小 `overview_delivery.chunk_tokens`（默认 7000）。
4. 上下文压缩后：先前认知作废，必须用新的 `refresh_event_id` + `refresh_reasons=["context_compaction"]` 重跑完整 overview；`capacity_stop` 表示装不进上下文，不要重试。
5. 受管对象变更到达**最终稳定状态**后，只调一次 `aoci_maintain`；语义候选必须由模型基于证据撰写，`aoci_update_entry` 一次提交完整批次（不得截取批次、不得为传输上限缩减覆盖）。`remaining>0` 就再调 Maintain。
6. `repair_required`：只修命中的候选，重提同一完整批次。`stopped`：检查 failed_step / 错误 / Recovery，可证明零写入则重 Plan，Intent 可证明则 Resume。
7. 只读任务不调维护工具。
8. 输出口径：attestation 通过才可声称「完整读取并校验」；失败只能声称 delivery_verified / source-bound 继续，`model_attestation=fail` 时禁止无保留的完整系统认知声明。

## CLI 常用

```bash
aoci --repo <repo> status          # 对齐状态（条目/基线/漂移/待办）
aoci --repo <repo> doctor          # 环境与接入诊断
aoci --repo <repo> verify          # 治理校验（只读）
aoci --repo <repo> scan            # 建/重建 Baseline；--dry-run 只统计
aoci --repo <repo> config list|get|set <key> <value>
aoci --repo <repo> index inventory # 离线待索引清单
aoci --repo <repo> index header show
aoci --repo <repo> index agent guide --agent <claude|codex|cursor|opencode>
aoci --repo <repo> index root show|set <dir>|unset|list
aoci --repo <repo> scope rule add <name> --action exclude --pattern <dir> --pattern-kind directory --reason "<why>"
aoci --repo <repo> mcp             # stdio MCP server
```

## Bootstrap 顺序

1. `aoci init --repo <repo> --index-root <索引仓库>/<项目> --locale zh-CN`（外部布局）或 `aoci init --repo <repo> --locale zh-CN`（仓库内）。
2. **首次 scan 之前**决定范围：全量或先 `scope rule add` 排除模块（首次扫描后再缩范围属于受治理的 Scope Change）。
3. `aoci scan` 建 Baseline（外部布局会自动把索引根里的 Root/Volumes 记入 Baseline）。
4. 之后按 Guide 跑 Maintain/UpdateEntry 写 Entry（每轮上限约 50 条、响应预算 24KiB）。

`init` 的 Scope Proposal 会给出 `git_tracked / index / observe / exclude / estimated_whole_index_tokens / largest_directories`，用它判断要不要先收窄。

## 已知坑

- `scan` 用 Git 的忽略权威取文件：被忽略的正式资产会被拒绝（`formal_cognition_assets_git_ignored`）。外部布局正是为了不碰这条边界。
- 空索引时 `aoci_overview` 正常返回骨架（0 条），attestation 会判 fail —— 这是「空库」而非故障，别当 bug 报。
- 索引可以从历史会话里恢复：`~/.dsh/sessions/<项目>/<session>/session.v4.jsonl.zstd` 里保存着每次 `aoci_update_entry` 的完整 `new_entry` 参数，`zstd -dc` 后按 path 去重、用当前 Baseline 的 `source_sha256` 重放即可。
- 工具说明/Prompt/README 不能覆盖 `aoci_rules` 与 Guide 的机器事实；冲突时以机器返回为准。
