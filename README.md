# Fanuc通信库 (Go语言版)

[![Go Version](https://img.shields.io/badge/go-1.18+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

这是一个用Go语言编写的Fanuc数控机床通信库，专注于Fanuc CNC设备的网络通信。本库从C# HSL通信库翻译而来，提供了完整的中文注释和详细的使用说明。

## 🚀 功能特性

### Fanuc数控机床通信 (`pkg/cnc`)
- ✅ 支持Fanuc 0i系列数控系统
- ✅ 读取系统信息、运行状态、坐标信息
- ✅ 刀具信息管理和寿命监控
- ✅ 程序管理和模态信息读取
- ✅ 参数读写和报警信息获取
- ✅ 多语言支持和自动编码识别

## 📦 安装

```bash
go get github.com/fanuc-golang/fanuc-communication
```

## 🏗️ 项目结构

```
fanuc-golang/
├── pkg/
│   ├── common/          # 通用类型和网络基础
│   │   ├── types.go     # 基础数据类型和转换器
│   │   └── network.go   # 网络通信基类
│   └── cnc/             # Fanuc数控机床通信
│       ├── fanuc_message.go      # CNC消息格式
│       ├── fanuc_data_types.go   # CNC数据类型
│       └── fanuc_series0i.go     # 0i系列机床接口
├── cmd/examples/        # 示例代码
│   └── cnc_example.go   # 数控机床通信示例
└── docs/                # 文档目录
```

## 🔧 快速开始

### Fanuc数控机床通信示例

```go
package main

import (
    "fmt"
    "log"

    "github.com/fanuc-golang/fanuc-communication/pkg/cnc"
)

func main() {
    // 创建CNC接口实例
    fanucCNC := cnc.NewFanucSeries0i("192.168.1.200", 8193)

    // 连接到数控机床
    if result := fanucCNC.ConnectServer(); !result.IsSuccess {
        log.Fatalf("连接失败: %s", result.Message)
    }
    defer fanucCNC.DisconnectServer()

    // 读取系统信息
    sysResult := fanucCNC.ReadSystemInfo()
    if sysResult.IsSuccess {
        sysInfo := sysResult.Content
        fmt.Printf("系统名称: %s\n", sysInfo.SystemName)
        fmt.Printf("机床类型: %s\n", sysInfo.MachineType)
        fmt.Printf("轴数: %d\n", sysInfo.AxisCount)
    }

    // 读取当前状态
    statusResult := fanucCNC.ReadCurrentStatus()
    if statusResult.IsSuccess {
        status := statusResult.Content
        fmt.Printf("运行状态: %s\n", status.RunStatus.String())
        fmt.Printf("工作模式: %s\n", status.WorkMode.String())
        fmt.Printf("当前程序: %s\n", status.CurrentProgram)
    }

    // 读取刀具信息
    toolResult := fanucCNC.ReadToolInfo(1)
    if toolResult.IsSuccess {
        tool := toolResult.Content
        fmt.Printf("T1刀具: %s\n", tool.String())
        fmt.Printf("寿命使用率: %.1f%%\n", tool.GetLifePercentage())
    }
}
```

## 📖 详细API文档

### 数控机床通信接口

#### 系统信息
```go
// 读取系统信息
sysResult := cnc.ReadSystemInfo()
sysInfo := sysResult.Content

// 系统信息字段
fmt.Println(sysInfo.SystemName)    // 系统名称
fmt.Println(sysInfo.MachineType)   // 机床类型
fmt.Println(sysInfo.AxisCount)     // 轴数
```

#### 状态监控
```go
// 读取运行状态
statusResult := cnc.ReadCurrentStatus()
status := statusResult.Content

fmt.Println(status.RunStatus.String())   // 运行状态
fmt.Println(status.WorkMode.String())    // 工作模式
fmt.Println(status.CurrentProgram)       // 当前程序
fmt.Println(status.FeedRate)             // 进给速度
```

#### 坐标信息
```go
// 读取当前坐标
coordResult := cnc.ReadCurrentCoordinates()
coords := coordResult.Content

fmt.Println(coords.MachineCoords)   // 机械坐标
fmt.Println(coords.WorkCoords)      // 工件坐标
fmt.Println(coords.RelativeCoords)  // 相对坐标
```

#### 刀具管理
```go
// 读取单个刀具信息
toolResult := cnc.ReadToolInfo(1)
tool := toolResult.Content

fmt.Printf("刀具号: T%d\n", tool.ToolNumber)
fmt.Printf("刀具长度: %.3f\n", tool.ToolLength)
fmt.Printf("寿命使用率: %.1f%%\n", tool.GetLifePercentage())

// 检查刀具状态
if tool.IsToolWorn() {
    fmt.Println("刀具有磨损")
}
if tool.IsToolLifeExpired() {
    fmt.Println("刀具寿命到期")
}

// 读取所有刀具信息
allToolsResult := cnc.ReadAllToolInfo()
```

#### 程序管理
```go
// 读取当前程序
programResult := cnc.ReadCurrentProgram()

// 读取程序列表
listResult := cnc.ReadProgramList()
programs := listResult.Content
```

#### 参数操作
```go
// 读取参数
paramResult := cnc.ReadParameterValue(100)
paramValue := paramResult.Content

// 写入参数 (谨慎操作!)
writeResult := cnc.WriteParameterValue(100, 120)
```

## ⚠️ 重要提示

### 安全注意事项
1. **写入操作风险**: 所有写入操作（如I/O写入、参数修改）都可能影响设备运行，请在充分了解后果的情况下谨慎操作
2. **生产环境**: 在生产环境中使用前，请在测试环境中充分验证
3. **权限控制**: 确保只有授权人员能够执行写入操作
4. **备份重要数据**: 修改参数前请备份原始设置

### 网络配置
1. **IP地址**: 确保设备IP地址正确且网络可达
2. **端口配置**: 数控机床默认端口: 8193
3. **防火墙**: 确保防火墙允许相应端口通信
4. **网络延迟**: 工业网络环境建议使用有线连接以降低延迟

### 错误处理
```go
// 标准错误处理模式
result := cnc.ReadSystemInfo()
if !result.IsSuccess {
    log.Printf("操作失败: %s (错误码: %d)", result.Message, result.ErrorCode)
    return
}

// 使用返回的数据
data := result.Content
```

## 🔍 报文收发说明

### 数控机床通信协议

#### 连接初始化
```
1. 握手报文:
发送: A0 A0 A0 A0 00 01 01 01 00 02 00 02
接收: 确认报文

2. 系统信息读取:
发送: [8字节报文头] + [系统信息请求]
功能码: 0x18
接收: 系统信息数据 (256字节)
```

#### 状态读取报文
```
报文格式:
- 字节0: 功能码
  * 0x04: 读取运行状态
  * 0x26: 读取报警信息
  * 0x30: 读取坐标信息
  * 0x32: 读取刀具信息
  * 0x05: 读取程序信息
- 字节1: 数据类型 (通常为0)
- 字节2: 起始编号
- 字节3: 结束编号
- 字节4: 路径号
- 字节5: 保留 (0)
- 字节6-7: 操作路径 (大端序)
```

#### 参数操作报文
```
读取参数:
- 功能码: 0x12
- 参数号: 字节2-3 (大端序)

写入参数:
- 功能码: 0x13
- 参数号: 字节2-3 (大端序)
- 参数值: 字节8-11 (大端序)
```

## 🛠️ 开发和调试

### 编译运行
```bash
# 编译示例程序
go build -o cnc_example cmd/examples/cnc_example.go

# 运行示例
./cnc_example
```

### 调试建议
1. **网络连通性**: 先用ping测试设备IP是否可达
2. **端口测试**: 使用telnet测试端口是否开放
3. **日志记录**: 启用详细日志记录网络通信过程
4. **分步调试**: 从简单的连接测试开始，逐步增加功能

### 性能优化
1. **连接复用**: 避免频繁建立和断开连接
2. **批量操作**: 尽量批量读取多个地址的数据
3. **适当间隔**: 根据实际需求设置合理的轮询间隔
4. **错误重试**: 实现适当的重试机制处理临时网络故障

## 📄 许可证

本项目采用 MIT 许可证。详情请参阅 [LICENSE](LICENSE) 文件。

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

### 贡献指南
1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 📞 支持

如果您在使用过程中遇到问题，请：

1. 查看[示例代码](cmd/examples/)
2. 阅读[API文档](#详细api文档)
3. 提交 [Issue](https://github.com/fanuc-golang/fanuc-communication/issues)

## 🎯 路线图

- [ ] 增加更多Fanuc系列型号支持
- [ ] 添加设备状态监控面板
- [ ] 实现数据持久化和历史记录
- [ ] 增加设备发现和自动配置
- [ ] 支持MQTT和其他IoT协议集成
- [ ] 添加Web API接口

## 🔗 相关项目

- [HSL通信库](https://github.com/dathlin/HslCommunication) - 原始C#版本
- [Fanuc官方SDK](https://www.fanuc.co.jp/) - 官方开发包

---

**注意**: 本库仅用于学习和开发目的。在生产环境中使用时，请确保充分测试并遵循相关安全规范。