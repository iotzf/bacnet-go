# BACnet Go 实现

这是一个用 Go 语言实现的 BACnet/IP 协议库，支持基本的 Who-Is 广播和设备发现功能。

## 功能特性

- BACnet/IP 协议栈实现
- BVLC (BACnet Virtual Link Control) 编码
- NPDU (Network Protocol Data Unit) 编码  
- APDU (Application Protocol Data Unit) 编码
- 完整的 BACnet 服务支持：
  - 对象访问服务 (Object Access Services)
  - 控制服务 (Control Services)
  - 报警与事件服务 (Alarm and Event Services)
  - 文件访问服务 (File Access Services)
- Who-Is 广播工具
- UDP 广播发送和接收

## 项目结构

```
bacnet/
├── go.mod                    # Go 模块定义
├── internal/bacnet/         # BACnet 协议实现
│   ├── bvlc.go             # BVLC 编码器
│   ├── npdu.go             # NPDU 编码器
│   ├── apdu.go             # APDU 编码器
│   ├── frame.go            # 完整帧构建
│   ├── object_access.go    # 对象访问服务
│   ├── control_services.go # 控制服务
│   ├── alarm_event.go      # 报警与事件服务
│   └── file_access.go      # 文件访问服务
├── cmd/whois/              # Who-Is 命令行工具
│   └── main.go
├── cmd/bacnet/             # 完整 BACnet 工具
│   └── main.go
├── cmd/server/             # BACnet 服务端
│   └── main.go
├── cmd/config/             # 配置管理工具
│   └── main.go
├── cmd/read_property/      # Read Property 工具
│   └── main.go
├── cmd/cov_listener/       # COV 监听器
│   └── main.go
├── cmd/response_test/      # 响应测试工具
│   └── main.go
└── examples/               # 使用示例
    ├── usage.go
    └── server_example.go
```

## 安装和运行

### 1. 初始化模块

```bash
cd /home/zf/桌面/bacnet
go mod tidy
```

### 2. 运行 BACnet 服务端

```bash
# 启动 BACnet 服务端
go run cmd/server/main.go -device=123 -name="BACnet Go Server" -port=47808 -scenario=office

# 使用配置文件启动
go run cmd/server/main.go -config=server.json

# 启用详细日志
go run cmd/server/main.go -device=123 -verbose=true
```

### 3. 运行 BACnet 客户端工具

```bash
# 查看帮助
go run cmd/bacnet/main.go -h

# Who-Is 广播
go run cmd/bacnet/main.go -interface=eth0 -service=whois

# 读取设备属性
go run cmd/bacnet/main.go -interface=eth0 -service=read -device=123 -object=456 -type=8 -property=77

# 写入设备属性
go run cmd/bacnet/main.go -interface=eth0 -service=write -device=123 -object=456 -type=1 -property=85 -value=75.5

# 设备通信控制
go run cmd/bacnet/main.go -interface=eth0 -service=control -device=123

# COV 订阅
go run cmd/bacnet/main.go -interface=eth0 -service=cov -device=123 -object=456 -type=0

# COV 监听（订阅并接收通知）
go run cmd/bacnet/main.go -interface=eth0 -service=cov-listen -device=123 -object=456 -type=0 -timeout=60s

# 文件访问
go run cmd/bacnet/main.go -interface=eth0 -service=file -device=123 -object=789 -type=10
```

### 4. 响应测试工具

```bash
# 测试所有服务响应
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=all

# 测试特定服务响应
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=read
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=write
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=control
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=file
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=cov
```

### 5. 配置管理工具

```bash
# 创建配置文件
go run cmd/config/main.go -action=create -config=server.json -device=123 -name="BACnet Go Server"

# 验证配置文件
go run cmd/config/main.go -action=validate -config=server.json

# 转换配置文件格式
go run cmd/config/main.go -action=convert -config=server.json
```

### 6. 参数说明

- `-interface`: 网络接口名称（必需），如 `eth0`, `wlan0`
- `-port`: BACnet 端口，默认 47808
- `-timeout`: 监听响应的超时时间，默认 5 秒
- `-service`: 服务类型，可选：`whois`, `read`, `write`, `control`, `cov`, `cov-listen`, `file`
- `-device`: 目标设备 ID
- `-object`: 目标对象 ID
- `-type`: 对象类型（8=Device, 0=AnalogInput, 1=AnalogOutput, 10=File）
- `-property`: 属性 ID（77=ObjectName, 85=PresentValue）
- `-value`: 写入的值

## 使用示例

### 1. 发现网络中的 BACnet 设备

```bash
# 在有线网络接口上广播
go run cmd/bacnet/main.go -interface=eth0 -service=whois

# 在无线网络接口上广播，延长监听时间
go run cmd/bacnet/main.go -interface=wlan0 -service=whois -timeout=15s
```

### 2. 读取设备属性

```bash
# 读取设备名称
go run cmd/bacnet/main.go -interface=eth0 -service=read -device=123 -object=123 -type=8 -property=77

# 读取模拟输出当前值
go run cmd/bacnet/main.go -interface=eth0 -service=read -device=123 -object=456 -type=1 -property=85

# 使用专门的 Read Property 工具
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=1 -property=85

# 批量读取多个属性
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -multiple=true
```

### 3. 写入设备属性

```bash
# 写入模拟输出值
go run cmd/bacnet/main.go -interface=eth0 -service=write -device=123 -object=456 -type=1 -property=85 -value=75.5

# 写入二进制输出状态
go run cmd/bacnet/main.go -interface=eth0 -service=write -device=123 -object=789 -type=4 -property=85 -value=true
```

### 4. 设备控制

```bash
# 禁用设备通信
go run cmd/bacnet/main.go -interface=eth0 -service=control -device=123
```

### 5. COV 订阅和监听

```bash
# 订阅模拟输入的 COV
go run cmd/bacnet/main.go -interface=eth0 -service=cov -device=123 -object=456 -type=0

# 监听 COV 通知（订阅并实时接收属性变化）
go run cmd/bacnet/main.go -interface=eth0 -service=cov-listen -device=123 -object=456 -type=0 -timeout=60s

# 使用专门的 COV 监听器
go run cmd/cov_listener/main.go -interface=eth0 -device=123 -object=456 -type=0 -timeout=60s
```

### 6. 文件访问

```bash
# 读取文件
go run cmd/bacnet/main.go -interface=eth0 -service=file -device=123 -object=789 -type=10
```

### 输出示例

```
Sending Who-Is frame (8 bytes): 810b0008001008
Broadcasting to 192.168.1.255:47808 on interface eth0
Who-Is broadcast sent successfully!
Listening for responses for 5s...
Received 24 bytes from 192.168.1.100:47808: 810b0018010000100c0c020000...
Received 18 bytes from 192.168.1.101:47808: 810b0012010000100c0c020000...
Timeout reached, no more responses
```

## 协议实现说明

### BVLC (BACnet Virtual Link Control)
- 类型: 0x81 (BACnet/IP)
- 功能: 0x0B (Original-Broadcast-NPDU)
- 长度: 包含整个帧的长度

### NPDU (Network Protocol Data Unit)
- 版本: 0x01
- 控制: 0x00 (正常优先级，无路由)

### APDU (Application Protocol Data Unit)
- PDU 类型: 0x00 (Confirmed-Request), 0x10 (Unconfirmed-Request)
- 服务选择: 0x08 (Who-Is), 0x0c (ReadProperty), 0x0f (WriteProperty)

### 支持的服务

#### 对象访问服务 (Object Access Services)
- ReadProperty: 读取对象属性
- WriteProperty: 写入对象属性

#### 控制服务 (Control Services)
- DeviceCommunicationControl: 设备通信控制
- ReinitializeDevice: 重新初始化设备
- ConfirmedTextMessage: 确认文本消息

#### 报警与事件服务 (Alarm and Event Services)
- SubscribeCOV: 订阅 COV 通知
- UnsubscribeCOV: 取消 COV 订阅
- AcknowledgeAlarm: 确认报警
- GetAlarmSummary: 获取报警摘要

#### 文件访问服务 (File Access Services)
- AtomicReadFile: 原子读取文件
- AtomicWriteFile: 原子写入文件

## 开发说明

这个实现提供了完整的 BACnet/IP 协议栈，支持：
- Who-Is 广播和设备发现
- 对象属性读写
- 设备通信控制
- COV 订阅和报警处理
- 文件访问操作
- 可扩展的协议栈架构

如需扩展功能，可以在 `internal/bacnet/` 目录下添加更多编码器和解码器。

### 运行示例代码

```bash
# 运行服务示例
go run examples/usage.go

# 运行完整服务端示例
go run examples/server_example.go

# 测试响应处理
go run cmd/response_test/main.go -interface=eth0 -device=123 -test=all
```

## 注意事项

1. 需要 root 权限或适当的网络权限来发送广播
2. 确保防火墙允许 UDP 47808 端口
3. 网络接口必须支持广播
4. 某些网络配置可能限制广播流量

## 许可证

MIT License
