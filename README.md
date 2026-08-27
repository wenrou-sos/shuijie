# 水界

井下水害预警处置平台，提供读数接入、滑动窗口评估、告警状态流转、升级扫描、排水策略和证据封存。

## 运行

```powershell
go run ./cmd/shuijie
```

默认监听 `:8080`，可通过 `SHUIJIE_ADDR` 修改。开发默认使用内存存储。

## 验证

```powershell
go test ./... -count=1
go vet ./...
go build ./...
```

## 架构

领域规则位于 `internal/domain`，用例编排位于 `internal/application`，内存持久化位于 `internal/store`，HTTP 适配位于 `internal/transport`，后台扫描位于 `internal/worker`。
