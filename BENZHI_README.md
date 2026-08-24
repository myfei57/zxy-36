# V2XRSU 车路协同路侧单元消息分发平台

V2XRSU 面向车路协同路侧通信场景，覆盖路口命名空间与拓扑、RSU 注册与心跳状态、
事件消息优先级队列与全局序号分配、中继转发与租约、证书轮换与撤销列表、广播
调度与窗口、消息配额、全链路审计与操作控制台。所有数据以 JSON 文件持久化在
本地数据目录，无外部数据库依赖。

## 构建

```sh
go build ./...
```

## 运行

```sh
go run ./cmd/rsuctl -addr :8080 -data ./data -demo
```

加 `-demo` 会在空数据目录中写入演示路口、拓扑、RSU、中继租约与证书。服务启动后
访问：

- 总览首页 http://localhost:8080/
- RSU 状态页 http://localhost:8080/ui/rsu
- 消息广播页 http://localhost:8080/ui/messages
- 中继链路页 http://localhost:8080/ui/relays
- 证书管理页 http://localhost:8080/ui/certs

## API

服务同时暴露 `/api/*` JSON 接口，包括路口与拓扑、RSU 注册与心跳、消息发送与
确认、中继转发与租约、证书轮换与撤销、序号窗口、配额与审计流水等资源。

## 测试与静态检查

```sh
go test ./...
go vet ./...
```
