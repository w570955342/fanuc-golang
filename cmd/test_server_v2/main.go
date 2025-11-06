package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"time"
)

// ResponseInfo 响应信息结构
type ResponseInfo struct {
	Mode     uint16 // 模式
	Code     uint16 // 功能码
	DataType string // 数据类型描述
	Data     []byte // 响应数据
}

func main() {
	listener, err := net.Listen("tcp", ":8193")
	if err != nil {
		log.Fatal("启动服务器失败:", err)
	}
	defer listener.Close()

	fmt.Println("🚀 Fanuc CNC 模拟服务器V2启动在端口 8193 (基于C#协议)")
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

	buffer := make([]byte, 4096)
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
			fmt.Printf("回复: %d字节\n", len(response))
			fmt.Printf("回复内容: %s\n", hex.EncodeToString(response))
		} else {
			fmt.Println("❓ 未知请求，不予回复")
		}

		time.Sleep(10 * time.Millisecond)
	}

	fmt.Printf("=== 客户端 %s 连接结束 ===\n", clientAddr)
}

func processRequest(data []byte) []byte {
	if len(data) < 10 {
		return nil
	}

	// 检查是否为Fanuc消息格式
	if data[0] == 0xa0 && data[1] == 0xa0 && data[2] == 0xa0 && data[3] == 0xa0 &&
		data[4] == 0x00 && data[5] == 0x01 {

		// 检查是否为登录包
		if data[6] == 0x01 && data[7] == 0x01 {
			fmt.Println("🔑 Fanuc登录包")
			return createLoginResponse()
		}

		// 检查是否为CNC数据包
		if data[6] == 0x21 && data[7] == 0x01 {
			fmt.Println("📡 Fanuc CNC消息")

			// 解析内容长度
			contentLength := int(binary.BigEndian.Uint16(data[8:10]))
			fmt.Printf("内容长度: %d字节\n", contentLength)

			if len(data) < 10+contentLength {
				fmt.Printf("数据不完整，期望%d字节，实际%d字节\n", 10+contentLength, len(data))
				return nil
			}

			// 解析命令数量
			commandCount := 1 // 默认1个命令
			responses := make([]ResponseInfo, 0)

			if contentLength >= 2 {
				commandCount = int(binary.BigEndian.Uint16(data[10:12]))
				fmt.Printf("命令数量: %d\n", commandCount)

				// 解析每个命令
				offset := 12
				for i := 0; i < commandCount && offset < len(data); i++ {
					if offset+28 <= len(data) {
						cmd := data[offset : offset+28]
						fmt.Printf("命令%d: %s\n", i+1, hex.EncodeToString(cmd))

						cmdLen := binary.BigEndian.Uint16(cmd[0:2])
						mode := binary.BigEndian.Uint16(cmd[2:4])
						code := binary.BigEndian.Uint16(cmd[4:6])

						fmt.Printf("  长度:%d, 模式:%d, 功能码:0x%04X\n", cmdLen, mode, code)

						// 根据功能码生成特定响应
						response := createSpecificResponse(mode, code, cmd)
						responses = append(responses, response)

						offset += 28
					}
				}
			}

			// 返回多个响应
			if len(responses) > 0 {
				return createMultiResponseWithData(responses)
			}
			return createMultiResponse(commandCount)
		}
	}

	return nil
}

func createMultiResponse(commandCount int) []byte {
	// 创建标准的Fanuc CNC响应
	var buffer []byte

	// 消息头：a0 a0 a0 a0 00 01 21 01 00 XX
	header := []byte{0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x21, 0x01, 0x00, 0x00}
	buffer = append(buffer, header...)

	// 响应数量 (对应命令数量)
	responseCountBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(responseCountBytes, uint16(commandCount))
	buffer = append(buffer, responseCountBytes...)

	// 为每个命令创建一个响应
	for i := 0; i < commandCount; i++ {
		responseData := make([]byte, 32)
		// 模拟系统状态值
		binary.BigEndian.PutUint16(responseData[0:], 32)   // 数据长度
		binary.BigEndian.PutUint16(responseData[2:], 0x00) // 状态码 (成功)
		binary.BigEndian.PutUint16(responseData[6:], 0x00) // 错误码 (无错误)

		// 根据响应索引模拟不同的数据
		switch i {
		case 0: // 第一个响应 - 工作模式
			binary.BigEndian.PutUint16(responseData[8:], 0x03)  // 工作模式: 自动模式
			binary.BigEndian.PutUint16(responseData[10:], 0x01) // 运行状态
		case 1: // 第二个响应 - TM模式
			binary.BigEndian.PutUint16(responseData[8:], 0x02)  // TM模式
			binary.BigEndian.PutUint16(responseData[10:], 0x00) // 状态
		case 2: // 第三个响应 - 其他状态
			binary.BigEndian.PutUint16(responseData[8:], 0x04)  // 轴数量
			binary.BigEndian.PutUint16(responseData[10:], 0x14) // 刀具数量(20)
		default: // 其他响应
			binary.BigEndian.PutUint16(responseData[8:], 0x00)
			binary.BigEndian.PutUint16(responseData[10:], 0x00)
		}

		buffer = append(buffer, responseData...)
	}

	// 设置内容长度
	binary.BigEndian.PutUint16(buffer[8:10], uint16(len(buffer)-10))

	return buffer
}

func createLoginResponse() []byte {
	// 创建登录响应：a0 a0 a0 a0 00 01 01 01 00 00
	return []byte{0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x01, 0x01, 0x00, 0x00}
}

func createStandardResponse() []byte {
	return createMultiResponse(1)
}

// createSpecificResponse 根据功能码创建特定响应
func createSpecificResponse(mode, code uint16, cmd []byte) ResponseInfo {
	fmt.Printf("🎯 处理功能码: 0x%04X (模式:%d)\n", code, mode)

	response := ResponseInfo{
		Mode: mode,
		Code: code,
		Data: make([]byte, 32),
	}

	// 根据功能码生成不同的模拟数据
	switch code {
	case 0x0018: // ReadSysInfo - 系统信息
		response.DataType = "系统信息"
		binary.BigEndian.PutUint16(response.Data[0:], 32)   // 数据长度
		binary.BigEndian.PutUint16(response.Data[2:], 0x00) // 状态码
		// 模拟系统信息：系列号、版本等
		copy(response.Data[8:], "0i-MD")
		binary.BigEndian.PutUint16(response.Data[16:], 2023) // 版本年份

	case 0x0019: // ReadSpindleSpeedAndFeedRate - 主轴转速和进给率
		response.DataType = "主轴转速和进给率"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 1500) // 主轴转速 1500rpm
		binary.BigEndian.PutUint16(response.Data[10:], 150) // 进给率 150mm/min

	case 0x001A: // ReadFeedRate - 进给率
		response.DataType = "进给率"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 120) // 当前进给率 120%

	case 0x001B: // ReadSpindleSpeed - 主轴转速
		response.DataType = "主轴转速"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 2000) // 主轴转速 2000rpm

	case 0x001C: // ReadCurrentProgram - 当前程序
		response.DataType = "当前程序"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint32(response.Data[8:], 1001) // 程序号 O1001

	case 0x001D: // ReadSystemMacroValue - 系统宏变量
		response.DataType = "系统宏变量"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		// 模拟宏变量值 (Fanuc格式浮点数)
		putFanucFloat(response.Data[8:], 123.456)

	case 0x001E: // WriteSystemMacroValue - 写入系统宏变量
		response.DataType = "写入系统宏变量"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00) // 成功

	case 0x001F: // ReadToolOffset - 刀具偏置
		response.DataType = "刀具偏置"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		// 模拟刀具偏置值
		putFanucFloat(response.Data[8:], 0.05)   // X偏置
		putFanucFloat(response.Data[16:], -0.02) // Z偏置

	case 0x0020: // WriteToolOffset - 写入刀具偏置
		response.DataType = "写入刀具偏置"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00) // 成功

	case 0x0021: // ReadFanucAxisLoad - 轴负载
		response.DataType = "轴负载"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 35)  // X轴负载 35%
		binary.BigEndian.PutUint16(response.Data[10:], 28) // Y轴负载 28%
		binary.BigEndian.PutUint16(response.Data[12:], 42) // Z轴负载 42%

	case 0x0022: // ReadSpindleLoad - 主轴负载
		response.DataType = "主轴负载"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 65) // 主轴负载 65%

	case 0x0023: // ReadSystemAlarm - 系统报警
		response.DataType = "系统报警"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 0) // 无报警

	case 0x0024: // ReadAxisNames - 轴名称
		response.DataType = "轴名称"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		// 模拟轴名称
		response.Data[8] = 'X'
		response.Data[9] = 'Y'
		response.Data[10] = 'Z'
		response.Data[11] = 'A'

	case 0x0025: // ReadDiagnoss - 诊断数据
		response.DataType = "诊断数据"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint32(response.Data[8:], 12345) // 诊断值

	case 0x0026: // ReadCutterInfos - 刀具信息
		response.DataType = "刀具信息"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 1)    // 刀具号
		binary.BigEndian.PutUint16(response.Data[10:], 150) // 刀具长度
		binary.BigEndian.PutUint16(response.Data[12:], 20)  // 刀具直径

	case 0x0027: // ReadData - 读取通用数据
		response.DataType = "读取通用数据"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		// 从命令参数中获取要读取的数据类型
		dataType := binary.BigEndian.Uint16(cmd[8:10])
		switch dataType {
		case 1: // 位置数据
			putFanucFloat(response.Data[8:], 125.75) // X位置
		case 2: // 速度数据
			binary.BigEndian.PutUint16(response.Data[8:], 1800) // 当前速度
		default:
			binary.BigEndian.PutUint32(response.Data[8:], 0)
		}

	case 0x0028: // WriteData - 写入通用数据
		response.DataType = "写入通用数据"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00) // 成功

	case 0x0029: // ReadPMCData - 读取PMC数据
		response.DataType = "读取PMC数据"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		// 模拟PMC数据 - 根据地址类型返回不同数据
		pmcAddr := cmd[8] // PMC地址类型
		switch pmcAddr {
		case 'G': // G地址 - 输入信号
			response.Data[8] = 0x55 // 模拟输入状态
		case 'F': // F地址 - 输出信号
			response.Data[8] = 0xAA // 模拟输出状态
		case 'Y': // Y地址 - 输出
			response.Data[8] = 0x33
		case 'X': // X地址 - 输入
			response.Data[8] = 0xCC
		default:
			response.Data[8] = 0x00
		}

	case 0x002A: // WritePMCData - 写入PMC数据
		response.DataType = "写入PMC数据"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00) // 成功

	default: // 未知功能码
		response.DataType = "未知功能"
		binary.BigEndian.PutUint16(response.Data[0:], 32)
		binary.BigEndian.PutUint16(response.Data[2:], 0x00)
		binary.BigEndian.PutUint16(response.Data[8:], 0x04)  // 默认轴数量
		binary.BigEndian.PutUint16(response.Data[10:], 0x14) // 默认刀具数量(20)
	}

	fmt.Printf("📤 生成 %s 响应数据\n", response.DataType)
	return response
}

// createMultiResponseWithData 使用具体响应数据创建多响应包
func createMultiResponseWithData(responses []ResponseInfo) []byte {
	var buffer []byte

	// 消息头：a0 a0 a0 a0 00 01 21 01 00 XX
	header := []byte{0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x21, 0x01, 0x00, 0x00}
	buffer = append(buffer, header...)

	// 响应数量
	responseCountBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(responseCountBytes, uint16(len(responses)))
	buffer = append(buffer, responseCountBytes...)

	// 添加每个响应数据
	for _, response := range responses {
		buffer = append(buffer, response.Data...)
	}

	// 设置内容长度
	binary.BigEndian.PutUint16(buffer[8:10], uint16(len(buffer)-10))

	return buffer
}

// putFanucFloat 将浮点数转换为Fanuc格式并写入字节数组
func putFanucFloat(data []byte, value float64) {
	// Fanuc浮点格式：符号位 + 指数 + 尾数
	if value == 0.0 {
		// 零值特殊处理
		for i := 0; i < 8; i++ {
			data[i] = 0
		}
		return
	}

	// 获取IEEE 754格式
	bits := math.Float64bits(value)

	// 转换为Fanuc格式 (简化实现)
	// 实际Fanuc格式更复杂，这里提供基本转换
	binary.BigEndian.PutUint64(data, bits)
}
