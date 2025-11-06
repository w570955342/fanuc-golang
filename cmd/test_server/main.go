package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

// 自动响应的Fanuc CNC服务端 - 修正版
func main() {
	listener, err := net.Listen("tcp", ":8193")
	if err != nil {
		log.Fatal("启动服务器失败:", err)
	}
	defer listener.Close()

	fmt.Println("🚀 Fanuc CNC 模拟服务器启动在端口 8193 (修正消息格式)")
	fmt.Println("等待客户端连接...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("接受连接失败:", err)
			continue
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	clientAddr := conn.RemoteAddr().String()
	fmt.Printf("\n=== 客户端连接: %s ===\n", clientAddr)

	buffer := make([]byte, 1024)
	requestCount := 0

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				fmt.Printf("客户端 %s 断开连接\n", clientAddr)
			} else {
				fmt.Printf("读取数据错误: %v\n", err)
			}
			break
		}

		requestCount++
		data := buffer[:n]
		fmt.Printf("\n--- 请求 #%d (%d字节) ---\n", requestCount, n)
		fmt.Printf("收到: %s\n", hex.EncodeToString(data))

		response := processRequest(data)
		if response != nil {
			_, err = conn.Write(response)
			if err != nil {
				fmt.Printf("发送响应失败: %v\n", err)
				break
			}
			// 显示完整的消息头信息
			if len(response) >= 10 {
				contentLen := int(response[8])*256 + int(response[9])
				fmt.Printf("回复: 前16字节=%s, 后16字节=%s (%d字节) [头部长度字段=%d, 实际数据长度=%d]\n",
					hex.EncodeToString(response[:min(16, len(response))]),
					hex.EncodeToString(response[max(0, len(response)-16):]),
					len(response), contentLen, len(response)-10)
			} else {
				fmt.Printf("回复: %s (%d字节)\n", hex.EncodeToString(response), len(response))
			}
		} else {
			fmt.Println("❓ 未知请求，不予回复")
		}

		// 短暂延迟，避免过快处理
		time.Sleep(10 * time.Millisecond)
	}

	fmt.Printf("=== 客户端 %s 连接结束 ===\n", clientAddr)
}

func processRequest(data []byte) []byte {
	if len(data) < 4 {
		return nil
	}

	// 握手请求: A0 A0 A0 A0 00 01 01 01 00 02 00 02
	if len(data) >= 12 &&
		data[0] == 0xA0 && data[1] == 0xA0 &&
		data[2] == 0xA0 && data[3] == 0xA0 {

		fmt.Println("👋 握手请求")
		// 握手响应: A0 A0 A0 A0 00 01 01 00 00 00 (10字节)
		response, _ := hex.DecodeString("A0A0A0A0000101000000")
		return response
	}

	// 数据请求: 00 01 XX XX ...
	if len(data) >= 16 && data[0] == 0x00 && data[1] == 0x01 {
		dataLength := binary.BigEndian.Uint16(data[2:4])
		funcCode := data[8]

		fmt.Printf("📡 数据请求 - 功能码: 0x%02X, 数据长度: %d\n", funcCode, dataLength)

		switch funcCode {
		case 0x18: // 读取系统信息
			fmt.Println("   📋 系统信息请求")
			return createSystemInfoResponse()

		case 0x04: // 读取运行状态
			fmt.Println("   🏃 运行状态请求")
			return createStatusResponse()

		case 0x30: // 读取坐标信息
			fmt.Println("   📍 坐标信息请求")
			return createCoordinateResponse()

		case 0x26: // 读取报警信息
			fmt.Println("   🚨 报警信息请求")
			return createAlarmResponse()

		case 0x32: // 读取刀具信息
			fmt.Println("   🔧 刀具信息请求")
			return createToolResponse()

		case 0x05: // 读取当前程序
			fmt.Println("   💾 当前程序请求")
			return createProgramResponse()

		case 0x06: // 读取程序列表
			fmt.Println("   📜 程序列表请求")
			return createProgramListResponse()

		case 0x12: // 读取参数值
			paramNum := binary.BigEndian.Uint16(data[10:12])
			fmt.Printf("   ⚙️ 参数读取请求 - 参数%d\n", paramNum)
			return createParameterResponse(paramNum)

		case 0x19: // 读取语言设置
			fmt.Println("   🌐 语言设置请求")
			return createLanguageResponse()

		case 0x20: // 读取模态信息
			fmt.Println("   📊 模态信息请求")
			return createModalResponse()

		default:
			fmt.Printf("   ❓ 未知功能码: 0x%02X\n", funcCode)
			return createErrorResponse()
		}
	}

	return nil
}

// 创建消息头 (10字节)，内容长度放在第8、9字节 (大端序)
func createMessageHeader(contentLength int) []byte {
	header := make([]byte, 10)
	header[0] = 0x00 // 保留
	header[1] = 0x01 // 命令类型
	header[2] = 0x01 // 状态标识
	header[3] = 0x00 // 状态码 (成功)
	// header[4-7] 保持为0
	binary.BigEndian.PutUint16(header[8:], uint16(contentLength)) // 第8、9字节为数据内容长度
	return header
}

// 创建系统信息响应 (266字节: 10字节头 + 256字节数据)
func createSystemInfoResponse() []byte {
	header := createMessageHeader(256)

	// 数据部分 256字节
	data := make([]byte, 256)

	// 系统名称 (32字节)
	copy(data[0:], []byte("FANUC Series 0i-MD"))

	// 系统版本 (32字节)
	copy(data[32:], []byte("09.00.00"))

	// 机床类型 (32字节)
	copy(data[64:], []byte("Milling Machine"))

	// 序列号 (32字节)
	copy(data[96:], []byte("ABC123456"))

	// 轴数 = 3 (大端序)
	binary.BigEndian.PutUint16(data[128:], 3)

	// 主轴数 = 1
	binary.BigEndian.PutUint16(data[130:], 1)

	// 刀具数 = 32
	binary.BigEndian.PutUint16(data[132:], 32)

	return append(header, data...)
}

// 创建运行状态响应 (74字节: 10字节头 + 64字节数据)
func createStatusResponse() []byte {
	header := createMessageHeader(64)

	data := make([]byte, 64)

	// 运行状态 = 3 (运行中)
	binary.BigEndian.PutUint16(data[0:], 3)

	// 工作模式 = 3 (自动模式)
	binary.BigEndian.PutUint16(data[2:], 3)

	// 当前行号 = 200
	binary.BigEndian.PutUint32(data[4:], 200)

	// 进给速度 = 1500.0 mm/min (IEEE 754 双精度浮点数，大端序)
	binary.BigEndian.PutUint64(data[8:], 0x4097700000000000)

	// 主轴转速 = 3000.0 RPM
	binary.BigEndian.PutUint64(data[16:], 0x40A7700000000000)

	// 当前程序名 = "O1234"
	copy(data[24:], []byte("O1234"))

	return append(header, data...)
}

// 创建坐标信息响应 (82字节: 10字节头 + 72字节数据 = 3轴x24字节)
func createCoordinateResponse() []byte {
	header := createMessageHeader(72)

	data := make([]byte, 72) // 3轴 * 24字节

	// X轴 - 机械坐标: 150.5
	binary.BigEndian.PutUint64(data[0:], 0x4062D00000000000)
	// X轴 - 工件坐标: 50.5
	binary.BigEndian.PutUint64(data[8:], 0x4049400000000000)
	// X轴 - 相对坐标: 0.0
	binary.BigEndian.PutUint64(data[16:], 0x0000000000000000)

	// Y轴 - 机械坐标: 200.25
	binary.BigEndian.PutUint64(data[24:], 0x4069040000000000)
	// Y轴 - 工件坐标: 100.25
	binary.BigEndian.PutUint64(data[32:], 0x4059040000000000)
	// Y轴 - 相对坐标: 0.0
	binary.BigEndian.PutUint64(data[40:], 0x0000000000000000)

	// Z轴 - 机械坐标: 50.0
	binary.BigEndian.PutUint64(data[48:], 0x4049000000000000)
	// Z轴 - 工件坐标: -50.0
	binary.BigEndian.PutUint64(data[56:], 0xC049000000000000)
	// Z轴 - 相对坐标: 0.0
	binary.BigEndian.PutUint64(data[64:], 0x0000000000000000)

	return append(header, data...)
}

// 创建报警信息响应 (26字节: 10字节头 + 16字节数据, 无报警)
func createAlarmResponse() []byte {
	header := createMessageHeader(16)
	data := make([]byte, 16) // 全部为0表示无报警
	return append(header, data...)
}

// 创建刀具信息响应 (90字节: 10字节头 + 80字节数据)
func createToolResponse() []byte {
	header := createMessageHeader(80)

	data := make([]byte, 80)

	// 刀具号 = 1
	binary.BigEndian.PutUint16(data[0:], 1)

	// 刀具偏置 = 1
	binary.BigEndian.PutUint16(data[2:], 1)

	// 刀具状态 = 1 (使用中)
	binary.BigEndian.PutUint16(data[4:], 1)

	// 刀具长度 = 150.5 mm
	binary.BigEndian.PutUint64(data[8:], 0x4062D00000000000)

	// 刀具直径 = 10.0 mm
	binary.BigEndian.PutUint64(data[16:], 0x4024000000000000)

	// 刀具磨损 = 0.025 mm
	binary.BigEndian.PutUint64(data[24:], 0x3F9999999999999A)

	// 刀具寿命 = 36000 秒
	binary.BigEndian.PutUint32(data[32:], 36000)

	// 已用寿命 = 18000 秒 (50%)
	binary.BigEndian.PutUint32(data[36:], 18000)

	// 刀具注释 = "End Mill 10mm"
	copy(data[40:], []byte("End Mill 10mm"))

	return append(header, data...)
}

// 创建当前程序响应 (74字节: 10字节头 + 64字节数据)
func createProgramResponse() []byte {
	header := createMessageHeader(64)

	data := make([]byte, 64)
	copy(data, []byte("O1234")) // 当前程序名

	return append(header, data...)
}

// 创建程序列表响应 (106字节: 10字节头 + 96字节数据 = 3个程序x32字节)
func createProgramListResponse() []byte {
	header := createMessageHeader(96)

	data := make([]byte, 96)         // 3个程序
	copy(data[0:], []byte("O1234"))  // 程序1
	copy(data[32:], []byte("O5678")) // 程序2
	copy(data[64:], []byte("O9101")) // 程序3

	return append(header, data...)
}

// 创建参数值响应 (18字节: 10字节头 + 8字节数据)
func createParameterResponse(paramNum uint16) []byte {
	header := createMessageHeader(8)

	data := make([]byte, 8)

	// 根据参数号返回不同值
	var paramValue uint32
	switch paramNum {
	case 1:
		paramValue = 0 // 单位设定
	case 11:
		paramValue = 1 // 输入单位
	case 100:
		paramValue = 120 // 快速倍率
	case 1001:
		paramValue = 3000 // 主轴最高转速
	default:
		paramValue = 100 // 默认值
	}

	binary.BigEndian.PutUint32(data[0:], paramValue)

	return append(header, data...)
}

// 创建语言设置响应 (14字节: 10字节头 + 4字节数据)
func createLanguageResponse() []byte {
	header := createMessageHeader(4)

	data := make([]byte, 4)
	binary.BigEndian.PutUint32(data, 12) // 中文GB2312

	return append(header, data...)
}

// 创建模态信息响应 (42字节: 10字节头 + 32字节数据)
func createModalResponse() []byte {
	header := createMessageHeader(32)

	data := make([]byte, 32)
	// 简化的模态信息: G01 M03 F1500 S3000 T01
	copy(data, []byte("G01 M03 F1500 S3000 T01"))

	return append(header, data...)
}

// 创建错误响应
func createErrorResponse() []byte {
	header := make([]byte, 10)
	header[0] = 0x00 // 保留
	header[1] = 0x01 // 命令类型
	header[2] = 0x01 // 状态标识
	header[3] = 0x01 // 状态码 (失败)
	// header[4-7] 保持为0
	binary.BigEndian.PutUint16(header[8:], 4) // 内容长度 = 4

	data := []byte{0x01, 0x00, 0x00, 0x00} // 错误码
	return append(header, data...)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
