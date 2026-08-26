基于 Go 实现的制药洁净车间 CIP/SIP 清洗灭菌系统项目，一款制药工艺设备控制服务，完成配液罐/管路在线清洗与在线灭菌流程、批次追溯与联锁管理。

# PharmaCIPSIP

## 功能

- 配液罐与管路在线清洗（CIP）：水洗、碱洗、酸洗、纯水冲洗分步执行，阀门切换与温度确认联动。
- 在线灭菌（SIP）：加热、保温、降温状态机，保温温度稳定确认后才允许出罐。
- 批次管理：批次下发、清洗段推进、就地取样让位、完成归档。
- 联锁管理：灭菌未完成禁止出罐，取样期间自动流程暂停。
- 批次追溯：逐条批记录落盘，记录链指纹校验。
- 告警与事件：工艺告警分级上报，实时事件推送。

## 构建与运行

```bash
go build -mod=vendor ./...
go vet -mod=vendor ./...
go test -mod=vendor ./...
go run ./cmd/server -addr 127.0.0.1:8090 -dir data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## 主要接口

- `GET /api/status` 批次、灭菌、阀门、告警总览。
- `POST /api/batch/advance` 推进当前清洗段。
- `POST /api/batch/local` 设置就地取样状态。
- `POST /api/batch/unload` 出罐放行（灭菌完成校验）。
- `POST /api/sip/sterilize` 启动灭菌保温。
- `GET /ws/console` 实时事件流。

## 配置

环境变量以 `PHARMA_` 前缀配置监听地址、数据目录与各阶段超时。
