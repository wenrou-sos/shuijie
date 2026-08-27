基于 Go 实现的井下水害预警后端项目，一款负责传感器读数评估、告警处置、事故协同和证据封存的服务平台。

# 本智评测环境

构建镜像：

```bash
./build_benzhi_docker.sh shuijie-benzhi linux/amd64
```

进入容器后可直接运行：

```bash
go build ./...
go test ./... -count=1
go run ./cmd/shuijie
```
