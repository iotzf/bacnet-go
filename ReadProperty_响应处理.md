# BACnet Read Property 响应处理详解

## 概述

Read Property 是 BACnet 协议中最常用的服务之一，用于读取设备对象的属性值。当发送 Read Property 请求后，设备会返回相应的响应，包含请求的属性值或错误信息。

## Read Property 的完整流程

### 1. 发送 Read Property 请求

```bash
# 读取设备名称
go run cmd/bacnet/main.go -interface=eth0 -service=read -device=123 -object=123 -type=8 -property=77

# 读取模拟输出的当前值
go run cmd/bacnet/main.go -interface=eth0 -service=read -device=123 -object=456 -type=1 -property=85

# 使用专门的 Read Property 工具
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=1 -property=85
```

### 2. 请求报文结构

```
BVLC Header (4 bytes):
├── Type: 0x81 (BACnet/IP)
├── Function: 0x0B (Original-Broadcast-NPDU)
└── Length: 整个帧长度

NPDU (2 bytes):
├── Version: 0x01
└── Control: 0x00 (正常优先级)

APDU (ReadProperty Request):
├── PDU Type: 0x00 (Confirmed-Request)
├── Invoke ID: 0x01
├── Service Choice: 0x0c (ReadProperty)
├── Object ID: 目标对象ID (4 bytes: type + instance)
└── Property ID: 属性ID (1 byte)
```

### 3. 响应报文结构

```
BVLC Header (4 bytes):
├── Type: 0x81 (BACnet/IP)
├── Function: 0x0B (Original-Broadcast-NPDU)
└── Length: 整个帧长度

NPDU (2 bytes):
├── Version: 0x01
└── Control: 0x00

APDU (ReadProperty Response):
├── PDU Type: 0x30 (Complex ACK)
├── Invoke ID: 0x01 (与请求匹配)
├── Service Choice: 0x0c (ReadProperty)
├── Object ID: 对象ID (4 bytes: type + instance)
├── Property ID: 属性ID (1 byte)
└── Property Value: 属性值 (BER编码)
```

## 响应数据解析

### 1. 成功响应示例

当属性读取成功时，响应包含以下信息：

```
=== ReadProperty Response ===
ReadProperty Response:
  Invoke ID: 1
  Object ID: 456 (Type: 1)
  Property ID: 85
  Property Value: 25.5
  Value Type: uint32
============================
Formatted Value: 25.50
```

### 2. 错误响应示例

当属性读取失败时，响应包含错误信息：

```
=== ReadProperty Response ===
ReadProperty Response:
  Invoke ID: 1
  Object ID: 456 (Type: 1)
  Property ID: 85
  Error Class: 3
  Error Code: 1
  Error: Property Error
============================
```

### 3. 支持的属性类型

#### 常用属性 ID

| 属性ID | 属性名称 | 数据类型 | 描述 |
|--------|----------|----------|------|
| 77 | Object Name | String | 对象名称 |
| 75 | Object Type | Enumerated | 对象类型 |
| 85 | Present Value | Real | 当前值 |
| 28 | Description | String | 描述 |
| 74 | Device Type | Enumerated | 设备类型 |
| 44 | Firmware Revision | String | 固件版本 |
| 121 | Vendor Name | String | 厂商名称 |
| 70 | Model Name | String | 型号名称 |

#### 数据类型解析

- **Unsigned Integer (0x21)**: 无符号整数
- **Signed Integer (0x22)**: 有符号整数
- **Real (0x44)**: 浮点数
- **Boolean (0x91)**: 布尔值
- **Character String (0x4e)**: 字符串
- **Enumerated (0x55)**: 枚举值
- **Date (0x75)**: 日期
- **Time (0x76)**: 时间

## 编程接口

### 1. 解析 Read Property 响应

```go
// 解析接收到的 Read Property 响应
response, err := bacnet.ParseReadPropertyResponse(apduData)
if err != nil {
    log.Printf("Failed to parse ReadProperty response: %v", err)
    return
}

// 检查是否有错误
if response.ErrorClass != 0 || response.ErrorCode != 0 {
    fmt.Printf("Error: %s\n", getErrorMessage(response.ErrorClass, response.ErrorCode))
    return
}

// 获取属性值
fmt.Printf("Property %d (%s): %v\n", 
    response.PropertyID, 
    bacnet.GetPropertyName(response.PropertyID),
    response.PropertyValue)
```

### 2. 批量读取属性

```go
// 定义要读取的属性列表
properties := []uint32{
    bacnet.PropObjectName,        // 77
    bacnet.PropPresentValue,      // 85
    bacnet.PropDescription,       // 28
    bacnet.PropFirmwareRevision,  // 44
}

// 逐个发送请求
for _, propID := range properties {
    apdu := bacnet.BuildReadPropertyAPDU(objectID, objectType, propID)
    // ... 发送请求并处理响应
}
```

### 3. 错误处理

```go
func handleReadPropertyError(errorClass, errorCode uint8) {
    switch errorClass {
    case 0:
        fmt.Println("No Error")
    case 1:
        fmt.Println("Device Error")
    case 2:
        fmt.Println("Object Error")
    case 3:
        fmt.Println("Property Error")
    case 4:
        fmt.Println("Resource Error")
    case 5:
        fmt.Println("Security Error")
    case 6:
        fmt.Println("Communication Error")
    case 7:
        fmt.Println("Configuration Error")
    default:
        fmt.Printf("Unknown Error Class %d, Code %d\n", errorClass, errorCode)
    }
}
```

## 实际使用示例

### 1. 读取设备信息

```bash
# 读取设备名称
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -property=77

# 读取设备类型
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -property=74

# 读取固件版本
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -property=44
```

### 2. 读取模拟量值

```bash
# 读取模拟输入当前值
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=0 -property=85

# 读取模拟输出当前值
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=789 -type=1 -property=85
```

### 3. 批量读取多个属性

```bash
# 使用 -multiple 标志读取多个常用属性
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -multiple=true
```

### 4. 输出示例

```
=== Reading Property 77: Object Name ===
Sending ReadProperty request (8 bytes): 00010c004d007b
Received 15 bytes from 192.168.1.100:47808
Raw response: 810b000f30010c004d007b4e05446576696365
APDU data: 30010c004d007b4e05446576696365
=== Parsed Response ===
ReadProperty Response:
  Invoke ID: 1
  Object ID: 123 (Type: 8)
  Property ID: 77
  Property Value: Device
  Value Type: string
======================
Formatted Value: "Device"
```

## 高级功能

### 1. 对象列表读取

```bash
# 读取设备对象列表
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=123 -type=8 -property=76
```

### 2. 状态标志读取

```bash
# 读取对象状态标志
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=0 -property=111
```

### 3. 单位信息读取

```bash
# 读取对象单位
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=0 -property=117
```

## 注意事项

### 1. 设备兼容性
- 确保目标设备支持请求的属性
- 检查设备的 Conformance Class
- 验证对象是否存在

### 2. 网络配置
- 确保防火墙允许 UDP 47808 端口
- 检查网络连通性
- 验证设备网络配置

### 3. 错误处理
- 处理超时情况
- 实现重试机制
- 记录错误日志

### 4. 性能优化
- 避免频繁的单个属性读取
- 使用批量读取减少网络负载
- 实现缓存机制

## 调试技巧

### 1. 使用网络抓包工具
```bash
# 使用 tcpdump 抓取 BACnet 流量
sudo tcpdump -i eth0 -n port 47808
```

### 2. 启用详细日志
```bash
# 启用调试输出
go run cmd/read_property/main.go -interface=eth0 -device=123 -object=456 -type=0 -property=85 -timeout=10s
```

### 3. 验证响应格式
- 检查 APDU 类型 (0x30)
- 验证服务选择 (0x0c)
- 确认对象ID和属性ID

通过以上机制，您可以有效地读取和处理 BACnet 设备的属性值，实现完整的数据采集功能。
