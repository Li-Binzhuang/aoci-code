---
name: aoci
description: "Use when working with the AOCI-CODE repository cognition layer (aoci.txt / Volumes v1 index, aoci_* MCP tools): init/onboard, scan, session contract, rules/overview/attestation, maintain and update_entry authoring, scope governance, database cognition, or when the user asks about AOCI behavior, constraints, or troubleshooting."
---

# AOCI-CODE — 仓库认知层

AOCI 在仓库根维护一个**模型撰写、机器校验**的认知索引，每个受管文件/数据库表一条 Entry，用标签 + F/R/A/S 表达职责、关系、契约、非显然约束。它编码的是 AST 拿不到的东西：**为什么这样设计、改的时候会踩什么坑**。

与 CodeGraph 分工：CodeGraph 给结构事实，AOCI 给语义判断。两者不重复。

本地构建：仓库在 `~/Documents/deepseek-harness/default-workspace/aoci-code`，工作分支 `feat/aoci-mux`。**必须装这个分支的构建，不能装纯上游 main**：上游 v0.2.0 没有外部索引映射（没有 `internal/assetroot/`、没有 `aoci index root` 命令，`cognition.Load` 直接 join 仓库根），而本机 3 个外部索引全靠这个分支携带的 index-roots.json 映射特性——装纯上游构建会让映射失效、`status` 归 0 条（2026-12-17 实测踩过）。

```bash
cd ~/Documents/deepseek-harness/default-workspace/aoci-code
git merge main            # main 更新后先合进来（该分支 = main + assetroot/mux 本地补丁）
make build && cp build/aoci ~/.local/bin/aoci   # make build 对已装 semver release 有防覆盖护栏
```

skill 源文件在 `contrib/aoci-skill/SKILL.md`；部署副本 `~/.agents/skills/aoci/SKILL.md`（实体拷贝，非软链；2026-12-09 起 skill 统一收敛到 `~/.agents/skills`）。改完源文件需手动同步部署副本。

## 布局：Volumes v1（0.2.0 起唯一可写布局）

正式资产四个文件：`aoci.txt`（Root：仓库身份/项目概览/跨域边界）、`aoci.meta.txt`（共享协议与字典）、`aoci.code.txt`（Code section 与文件 Entry），数据库表认知写入 Database Volume（表格 FRAS，证据来自已接受的 Schema Evidence）。`aoci.txt` 带 `#AOCI-ROOT-MANIFEST` 行即 Volumes 仓库；没有就是 **Legacy 单文件布局——0.2.0 起只读**：读照常，一切写入返回 `legacy_read_only_migrate_required`。迁移走 `aoci cognition onboard start --json`（start → next 领撰写任务 → 写 `cognition-layout-candidate/v1` → preview → prepare 宿主对话框人工批准 → apply，全程按返回的 `next_commands` 走）。

索引放哪，两种模型（本机用第 2 种）：

1. **上游 v0.2.0 模型**：索引四个文件放进源仓库的某个 checkout 里运行；`config.index_path` 只接受仓库内相对路径（禁止 `..` 与绝对路径）；0.2.0 新建的索引 section root 记 checkout 中立的 `/<repository>`，旧索引用 `aoci index relocate` 改写（一次 receipted 事务，崩溃后重跑可续）。
2. **本机现行：外部索引仓库（feat/aoci-mux 本地特性）**：正式资产整体搬到 `~/IdeaProjects/aoci-indices/<项目>`，源仓库零写入。映射是机器级配置（`$AOCI_INDEX_ROOTS_FILE` → `~/.config/aoci/index-roots.json`），形如 `{"version":1,"projects":{"/abs/源仓库":"/abs/索引根"}}`：

```bash
aoci init --repo <源仓库> --index-root ~/IdeaProjects/aoci-indices/<项目> --locale zh-CN
aoci index root show|set <dir>|unset|list --repo <源仓库>   # 仅 feat/aoci-mux 构建可用
```

行为要点（外部布局）：走查、Baseline 路径、Entry 身份（`code:<仓库相对路径>`）仍以**源仓库**为准；源仓库 `git status` 不再出现 AOCI 资产；索引根可以是独立 git 仓库；`init` 不写源仓库 `AGENTS.md` 与 `.gitattributes`。

硬约束（两种模型通用）：索引根与根内资产必须是常规目录/文件（不能软链、不能被子目录化）；正式资产被 Git 忽略会以 `formal_cognition_assets_git_ignored` 中止 `scan`（外部布局下源仓库不参与该判断，索引仓库参与）。

## MCP 工具

宿主经 AOCI mux 连到已有索引。调用时带上当前仓库的 `repo` 参数，仓库名和路由见 `aoci-mux` 技能。

| 工具 | 用途 |
|---|---|
| `aoci_rules` | 取当前会话运行合同（每个 Run 一次；v0.2.0 起体积约减半） |
| `aoci_overview` | 交付完整 Whole-Index；Volumes v1 可限定 scope=all/project/meta/code/database；支持 `delta_since` 增量与 `cognition-state/v2`；`capacity_stop`=装不进上下文，不要重试 |
| `aoci_header` | 只取 Header/字典 |
| `aoci_get_entries` | 按路径/目录读 Entry；Volumes v1 另接受 volume_id 与 `database://` 规范身份 |
| `aoci_search` | 关键词/标签检索 Entry |
| `aoci_maintain` | 受管内容**最终稳定后**领取机器签发的创作批次；intent 另有 `cognition_optimization` / `human_approval`（宿主对话框审批）/ `observe_review`；Code 可发并行 sibling 批（`code_cognition_parallel_batches` 默认 3、上限 4） |
| `aoci_update_entry` | 一次提交完整批次（不得截取、不得为传输预算缩减覆盖）；末批（remaining=0）带 `terminal_proof` 即收尾，verify/check/guide 不必再跑；孤儿 `removals` 与 `observe_review` 确认同批携带；`candidate_id`/`source_sha256` 可省略；Database 项用 `object_ref` + 顶层 `batch_id` |
| `aoci_remove_entry` | 仅限治理返回的孤儿候选 |
| `aoci_report` | 0.2.0 起只读、不再登记；不确定性由 Maintain findings 与 Guide 承载 |

## 会话协议（按 `aoci_rules` 执行，不要在别处自造流程）

1. 每个新 Run：`aoci_rules` 一次 → `aoci_overview` 一次。
2. `continuation_required=true`：原样提交 `next_cursor`（v2: 游标约 55 字节），**每块单独一次调用**，不得合并到脚本、不得用 search/entry 补缺块；块尾按提示提交 `host_delivery_confirmation`，完整链结束后提交一次 `model-cognition-attestation/v1`（原样回绑 Challenge 哈希，按 attestation_prompt 作答）。
3. Host 截断某块：同一 cursor 重取一次；仍截断才停，建议用户调小 `overview_delivery.chunk_tokens`（默认 7000）。
4. 上下文压缩后：先前认知作废，用新的 `refresh_event_id` + `refresh_reasons=["context_compaction"]` 重跑完整 overview；`delivery_mode=capacity_stop` 会终止重载循环，不要重试。
5. 受管对象到达**最终稳定状态**后调 `aoci_maintain`（不要逐文件维护）；语义候选必须由模型基于证据撰写，`aoci_update_entry` 一次提交完整批次。`remaining>0` 或返回 `next_action` 就继续，直到 aligned 即停。
6. `repair_required`：只修命中的候选，重提同一完整批次。`stopped`：检查 failed_step / 错误 / Recovery，可证明零写入则重 Plan，Intent 可证明则 Resume。
7. 数据库认知：凭证由用户经宿主环境提供；`aoci database verify` 因缺凭证跑不了时**必须停下告知用户数据库部分未校验**，不得把任务报成 aligned。
8. 只读任务不调维护工具。输出口径：attestation 通过才可声称「完整读取并校验」；失败只能声称 delivery_verified / source-bound 继续，`model_attestation=fail` 时禁止无保留的完整系统认知声明。

## CLI 常用

```bash
aoci --repo <repo> status [--deep]    # 对齐状态；--deep 仅 Legacy 读
aoci --repo <repo> doctor             # 环境诊断（含宿主二进制绑定、AGENTS.md 漂移）
aoci --repo <repo> verify | check     # 治理校验（只读；Volumes 下 terminal_proof 可代劳）
aoci --repo <repo> scan               # 建/重建 Baseline；--dry-run 只统计
aoci --repo <repo> scope rule add <name> --action exclude --pattern <dir> --pattern-kind directory --reason "<why>"
aoci --repo <repo> index inventory | header show | agent guide --agent <claude|codex|cursor|opencode|pi>
aoci --repo <repo> index root show|set <dir>|unset|list
aoci --repo <repo> index score        # 两种布局都可读；Volumes 下九维投影自治理事实
aoci --repo <repo> database verify | database source access --source <id> --json
aoci --repo <repo> mcp                # stdio MCP server
```

0.2.0 退役：`ai`、`index build/update/entries`、`index header draft|diff|apply`、`index agent plan|stage|header|curation`、`doctor --net`、`baseline scope`（→ `aoci scope`）。

## Bootstrap 顺序

1. `aoci init --repo <repo> [--index-root <索引仓库>/<项目>] --locale zh-CN`：0.2.0 新初始化即 Volumes v1（Code-only、语义留白），且该仓库**全机器必须 0.2.0**（`sensitive_name_rules: "v2"`，旧二进制拒写）。
2. **首次 scan 之前**决定范围：全量，或先 `scope rule add` 排除模块（首扫后再缩范围属受治理的 Scope Change）。
3. `aoci scan` 建 Baseline（外部布局会自动把索引根里的 Root/Volumes 记入 Baseline）。
4. 之后按 Guide 跑 Maintain/UpdateEntry 写 Entry（每轮上限约 50 条、响应预算 24KiB；单个 Code 批 2 万源码行封顶，大文件独占一批）。

`init` 的 Scope Proposal 会给出 `git_tracked / index / observe / exclude / estimated_whole_index_tokens / largest_directories`，用它判断要不要先收窄。

## 已知坑

- `scan` 用 Git 的忽略权威取文件：被忽略的正式资产会被拒绝（`formal_cognition_assets_git_ignored`）。外部布局正是为了不碰这条边界。
- 空索引时 `aoci_overview` 正常返回骨架（0 条），attestation 判 fail —— 这是「空库」而非故障，别当 bug 报。
- 升级 0.2.0 后一切写入 `close_pending_recovery`：多半是 0.1.x 留下的 `.aoci/transactions/entries-*.json` 收据，按 `docs/troubleshooting.md` 的两种已验证情形处理，别乱删。
- 优化批次修完仍报 `retry_same_cognition_optimization_batch`（rc16 起）：说明批次其实已落盘，改为跑一次无参 `aoci_maintain` 领当前机器批，再继续 `intent=cognition_optimization`，不要原地重试。
- 0.2.0 起 `logs`、`run` 不再内建排除：同名 tracked 目录会变成 missing entries，需补写 Entry 或加 `exclude_dirs` 后 `aoci scope activate`。
- 索引可从历史会话恢复：`~/.dsh/sessions/<项目>/<session>/session.v4.jsonl.zstd` 存有每次 `aoci_update_entry` 的完整 `new_entry` 参数，`zstd -dc` 后按 path 去重、用当前 Baseline 的 `source_sha256` 重放。
- 工具说明/Prompt/README 不能覆盖 `aoci_rules` 与 Guide 的机器事实；冲突时以机器返回为准。
