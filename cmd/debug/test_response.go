package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"github.com/fanuc-golang/fanuc-communication/pkg/cnc"
)

func main() {
	fmt.Println("=== 测试响应解析 ===")

	// 创建CNC客户端
	fanucCNC := cnc.NewFanucSeries0i("127.0.0.1", 8193)

	// 连接服务器
	result := fanucCNC.ConnectServer()
	if !result.IsSuccess {
		fmt.Printf("连接失败: %s\n", result.Message)
		return
	}

	fmt.Println("✓ 连接成功")

	// 构建系统信息请求
	request := fanucCNC.BuildReadArray(
		fanucCNC.BuildReadSingle(0x19, 0, 0, 0, 0, 0), // 工作模式
		fanucCNC.BuildReadSingle(0xE1, 0, 0, 0, 0, 0), // TM模式
		fanucCNC.BuildReadSingle(0x98, 0, 0, 0, 0, 0), // 其他状态
	)

	fmt.Printf("发送请求: %s\n", hex.EncodeToString(request))

	// 发送请求并接收响应
	fmt.Println("开始发送请求并接收响应...")
	read := fanucCNC.ReadFromCoreServer(request)
	if !read.IsSuccess {
		fmt.Printf("读取失败: %s\n", read.Message)
		fanucCNC.DisconnectServer()
		return
	}

	fmt.Printf("收到响应 (%d字节): %s\n", len(read.Content), hex.EncodeToString(read.Content))

	// 跳过10字节消息头，解析内容部分
	if len(read.Content) <= 10 {
		fmt.Println("❌ 响应数据太短")
		return
	}

	content := read.Content[10:] // 跳过10字节头
	fmt.Printf("内容部分 (%d字节): %s\n", len(content), hex.EncodeToString(content))

	// 解析响应数量
	if len(content) < 2 {
		fmt.Println("❌ 内容太短，无法解析响应数量")
		return
	}

	responseCount := int(binary.BigEndian.Uint16(content[0:2]))
	fmt.Printf("响应数量: %d\n", responseCount)

	// 解析每个响应
	offset := 2
	for i := 0; i < responseCount; i++ {
		if offset+2 > len(content) {
			fmt.Printf("❌ 响应%d: 数据不足\n", i+1)
			break
		}

		length := int(binary.BigEndian.Uint16(content[offset : offset+2]))
		fmt.Printf("响应%d: 长度=%d\n", i+1, length)

		if offset+length > len(content) {
			fmt.Printf("❌ 响应%d: 长度超出范围\n", i+1)
			break
		}

		responseData := content[offset+2 : offset+length]
		fmt.Printf("响应%d数据 (%d字节): %s\n", i+1, len(responseData), hex.EncodeToString(responseData))

		// 解析状态码
		if len(responseData) >= 8 {
			status := binary.BigEndian.Uint16(responseData[6:8])
			fmt.Printf("响应%d状态码: 0x%04X\n", i+1, status)
		}

		offset += length
	}

	fanucCNC.DisconnectServer()
	fmt.Println("✓ 已断开连接")
}
