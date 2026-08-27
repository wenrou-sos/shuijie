# 水界：井下水害预警处置平台

## 定位
水界为煤矿调度员、通风与地测工程师和泵房值守人员提供水位、涌水量、钻孔探水、排水泵状态的统一处置平台。系统接收传感器窗口，判定预警等级，给出处置范围与排水策略，并保留确认、升级、解除和证据封存链路。

非目标：不替代 PLC 闭环控制、不直接控制高压泵、不做人员考勤或生产报表。

## 核心实体与不变量
- SensorReading：矿区、传感器、指标、值、采集时间、接收时间和序号。采集时间允许迟到，但同一传感器序号幂等。
- WaterWindow：按矿区与指标聚合的时间窗口，保存样本、质量和计算统计量。
- Alert：由规则评估生成，状态为 `open/acknowledged/escalated/resolved/archived`。相同 `(site, rule, windowEnd)` 只允许一个活动告警。
- ResponsePlan：告警的撤离区域、泵组动作、确认期限与升级路线；发布后版本不可变。
- EvidenceBundle：告警解除前的读数、确认、泵状态和处置记录摘要，封存后内容和哈希不可变。
- 阈值包含进入/退出两套值（滞回）；窗口计算使用事件时间，迟到数据仅在允许的回溯范围内重算。

## 端到端工作流
1. 采集 -> 校验 -> 幂等入库 -> 更新滑动窗口 -> 规则评估 -> 创建或更新告警。
2. 调度员查看告警 -> 确认 -> 生成响应计划 -> 分派撤离区域和泵组 -> 记录执行结果。
3. 告警超时未确认或指标升级 -> 原子升级、追加通知、扩大撤离范围；重复升级请求必须幂等。
4. 指标低于退出阈值并持续稳定 -> 申请解除 -> 复核证据 -> 生成哈希封存包 -> 关闭告警。
5. 泵组心跳 -> 状态归一化 -> 排水能力评估；泵故障时切换备用策略并留下审计事件。

## 状态与失败行为
告警只能按 `open -> acknowledged -> escalated -> resolved -> archived`（允许 `open -> escalated`）推进；非法跳转返回冲突。数据库故障不应产生半个告警或半条升级通知。通知失败进入待重试队列，重试有指数退避和上限。过期窗口不会覆盖较新的窗口。

## 包职责
`internal/domain` 保存实体、值对象和策略；`internal/application` 编排采集、告警和处置；`internal/store` 提供内存持久化实现与事务边界；`internal/transport` 提供 HTTP 请求模型、校验和错误映射；`internal/worker` 负责升级扫描与泵状态刷新；`internal/config` 解析环境变量；`internal/observability` 提供结构化审计日志。

## 持久化与迁移
默认使用进程内存实现，接口按 `ReadingRepository`、`AlertRepository`、`EvidenceRepository` 分离，便于替换 PostgreSQL。生产迁移预留 `migrations/001_initial.sql`，写入采用版本号和幂等键约束。开发环境不依赖外部服务。

## API 契约
`POST /v1/readings` 接收读数；`GET /v1/alerts` 查询活动告警；`POST /v1/alerts/{id}/ack` 确认；`POST /v1/alerts/{id}/escalate` 升级；`POST /v1/alerts/{id}/resolve` 解除并封存证据；`GET /healthz` 和 `/readyz` 提供生命周期探针。

## 并发、幂等与校验
写入接口以 `site_id + sensor_id + sequence` 去重；告警创建在 store 锁内检查自然键；升级使用版本条件写。所有时间戳必须带时区，值不可为 NaN/Inf，指标和泵组必须属于请求矿区。服务使用 context 超时和优雅关闭。

## 测试计划与切片
切片一覆盖领域阈值滞回、窗口和状态机；切片二覆盖读数入库、幂等和告警编排；切片三覆盖 HTTP 校验、错误映射和探针；切片四覆盖升级扫描、证据哈希和泵策略。运行 `go test ./... -count=1`、`go vet ./...`、`go build ./...`。

## 规模目标
standard：至少 2,000 行非测试 Go、20 个非测试 Go 文件。每个文件对应一个业务职责，不使用生成填充或重复 CRUD。该项目为后端项目，不计入前端配额。
