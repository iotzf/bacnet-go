# BACnet COV 通知接收机制详解

## 概述

COV (Change of Value) 通知是 BACnet 协议中实现实时数据推送的核心机制。当订阅了某个对象的属性变化后，设备会在属性值发生变化时主动发送通知，而不是需要客户端轮询查询。

## COV 通知的完整流程

### 1. 订阅阶段 (Subscribe COV)

```bash
# 发送订阅请求
go run cmd/cov_listener/main.go -interface=eth0 -device=123 -object=456 -type=0
```

**发送的报文结构：**
```
BVLC Header (4 bytes):
- Type: 0x81 (BACnet/IP)
- Function: 0x0B (Original-Broadcast-NPDU)
- Length: 包含整个帧的长度

NPDU (2 bytes):
- Version: 0x01
- Control: 0x00 (正常优先级，无路由)

APDU (Subscribe COV):
- PDU Type: 0x00 (Confirmed-Request)
- Invoke ID: 0x01
- Service Choice: 0x05 (Subscribe COV)
- Device ID: 目标设备ID
- Object ID: 目标对象ID
- Lifetime: 订阅有效期 (0xffff = 永久)
- Issue Confirmed Notifications: true/false
```

### 2. 设备响应阶段

设备收到订阅请求后，会发送确认响应：

**Subscribe COV Response:**
```
APDU:
- PDU Type: 0x30 (Simple ACK)
- Invoke ID: 0x01 (与请求匹配)
- Service Choice: 0x05 (Subscribe COV)
```

### 3. COV 通知接收阶段

当被监控对象的属性值发生变化时，设备会主动发送 COV 通知：

**COV Notification 报文结构：**
```
BVLC Header (4 bytes):
- Type: 0x81 (BACnet/IP)
- Function: 0x0B (Original-Broadcast-NPDU)
- Length: 包含整个帧的长度

NPDU (2 bytes):
- Version: 0x01
- Control: 0x00

APDU (COV Notification):
- PDU Type: 0x02 (Unconfirmed-COV-Notification) 或 0x03 (Confirmed-COV-Notification)
- Process ID: 订阅进程ID
- Initiating Device: 发起设备ID
- Monitored Object: 被监控对象ID
- Time Remaining: 剩余时间
- List of Values: 属性值列表
```

## COV 通知的数据内容

### 通知类型

1. **Unconfirmed COV Notification (0x02)**
   - 设备主动推送，无需确认
   - 适用于实时性要求高的场景
   - 网络负载较小

2. **Confirmed COV Notification (0x03)**
   - 需要客户端确认
   - 保证数据可靠性
   - 适用于关键数据监控

### 属性值变化检测

COV 通知包含以下信息：

1. **Process ID**: 订阅进程的唯一标识
2. **Initiating Device**: 发送通知的设备ID
3. **Monitored Object**: 被监控的对象ID
4. **Time Remaining**: 订阅剩余时间
5. **List of Values**: 变化的属性值列表

### 支持的属性类型

- **Present Value (85)**: 当前值
- **Status Flags (111)**: 状态标志
- **Reliability (103)**: 可靠性
- **Out of Service (81)**: 服务状态
- **Units (117)**: 单位

## 实际使用示例

### 1. 启动 COV 监听器

```bash
# 监听模拟输入对象的变化
go run cmd/cov_listener/main.go -interface=eth0 -device=123 -object=456 -type=0 -timeout=60s
```

### 2. 接收到的通知示例

```
=== COV Notification #1 ===
COV Notification:
  Process ID: 1
  Initiating Device: 123
  Monitored Object: 456
  Time Remaining: 65535 seconds
  Values:
    Property 85: 25.5
    Property 111: 0
================================
```

### 3. 通知解析过程

1. **接收原始数据**: UDP 数据包
2. **解析 BVLC**: 提取 BACnet/IP 头部信息
3. **解析 NPDU**: 提取网络层信息
4. **解析 APDU**: 提取应用层数据
5. **解析 COV 通知**: 提取属性值变化信息

## 编程接口

### 解析 COV 通知

```go
// 解析接收到的 COV 通知
notification, err := bacnet.ParseCOVNotification(apduData)
if err != nil {
    log.Printf("Failed to parse COV notification: %v", err)
    return
}

// 获取属性值
for propID, value := range notification.ListOfValues {
    fmt.Printf("Property %d changed to: %v\n", propID, value)
}
```

### 监听 COV 通知

```go
// 创建 COV 监听器
conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: 47808})
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

// 发送订阅请求
frame := bacnet.BuildSubscribeCOVFrame(deviceID, objectID, objectType)
conn.WriteToUDP(frame, broadcastAddr)

// 监听通知
buffer := make([]byte, 1024)
for {
    n, addr, err := conn.ReadFromUDP(buffer)
    if err != nil {
        continue
    }
    
    // 解析并处理 COV 通知
    notification, err := bacnet.ParseCOVNotification(buffer[6:n])
    if err == nil {
        handleCOVNotification(notification)
    }
}
```

## 注意事项

### 1. 设备兼容性
- 确保目标设备支持 COV 通知
- 检查设备的 Conformance Class (通常需要 Class 3 及以上)
- 验证对象是否启用了 COV 通知

### 2. 网络配置
- 确保防火墙允许 UDP 47808 端口
- 检查网络接口的广播功能
- 验证设备网络连通性

### 3. 订阅管理
- 设置合适的订阅有效期
- 及时取消不需要的订阅
- 处理订阅超时情况

### 4. 错误处理
- 处理网络中断情况
- 实现重连机制
- 记录通知丢失情况

## 调试技巧

### 1. 使用网络抓包工具
```bash
# 使用 tcpdump 抓取 BACnet 流量
sudo tcpdump -i eth0 -n port 47808
```

### 2. 启用详细日志
```bash
# 启用调试输出
go run cmd/cov_listener/main.go -interface=eth0 -device=123 -object=456 -type=0 -timeout=30s
```

### 3. 验证订阅状态
- 检查设备是否发送了订阅确认
- 验证订阅参数是否正确
- 确认对象属性是否支持 COV

通过以上机制，您可以实现高效的实时数据监控，避免频繁的轮询查询，提高系统性能和响应速度。
