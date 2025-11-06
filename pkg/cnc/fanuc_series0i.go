package cnc

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/fanuc-golang/fanuc-communication/pkg/common"
)

// FanucSeries0i Fanuc 0i系列数控机床通信类
// 支持与Fanuc 0i系列数控系统进行通信，读取状态信息、程序信息、刀具信息等
type FanucSeries0i struct {
	*common.NetworkDoubleBase               // 继承网络双基类
	TextEncoding              string        // 文本编码，如果不清楚可以调用ReadLanguage方法自动匹配
	OperatePath               int16         // 操作路径信息，默认为1，多路径机床可设置其他值
	FanucSysInfo              *FanucSysInfo // 系统信息缓存
}

// NewFanucSeries0i 创建一个新的Fanuc 0i系列数控通信实例
// ipAddress: IP地址
// port: 端口号，默认8193
func NewFanucSeries0i(ipAddress string, port int) *FanucSeries0i {
	if port <= 0 {
		port = 8193 // 默认端口
	}

	fanuc := &FanucSeries0i{
		NetworkDoubleBase: common.NewNetworkDoubleBase(ipAddress, port),
		TextEncoding:      "utf-8",
		OperatePath:       1,
	}

	// 设置大端序字节转换器
	fanuc.ByteTransform = common.NewReverseBytesTransform()
	fanuc.ReceiveTimeOut = 30 * time.Second

	return fanuc
}

// GetNewNetMessage 获取新的网络消息实例
func (f *FanucSeries0i) GetNewNetMessage() common.INetMessage {
	return NewCNCFanucSeriesMessage()
}

// ReadFromCoreServer 重写读取数据方法，使用正确的消息类型
func (f *FanucSeries0i) ReadFromCoreServer(send []byte) *common.OperateResultWithData[[]byte] {
	if !f.IsConnected() {
		return common.NewFailedResultWithData[[]byte]("未连接到服务器", -1)
	}

	// 打印发送报文到控制台
	var sb strings.Builder
	sb.WriteString("send: ")
	for _, b := range send {
		fmt.Fprintf(&sb, "%02X ", b)
	}
	log.Println(sb.String())

	// 发送数据
	result := f.WriteToServer(send)
	if !result.IsSuccess {
		return common.NewFailedResultWithData[[]byte](result.Message, result.ErrorCode)
	}

	// 接收数据，使用正确的消息类型
	read := f.ReceiveByMessage(f.GetNewNetMessage())

	var sb1 strings.Builder
	sb1.WriteString("receive: ")
	for _, b := range read.Content {
		fmt.Fprintf(&sb1, "%02X ", b)
	}
	log.Println(sb1.String())

	return read
}

// ConnectServer 重写连接服务器方法，添加CNC特有的初始化
func (f *FanucSeries0i) ConnectServer() *common.OperateResult {
	// 先调用基类的连接方法
	result := f.NetworkDoubleBase.ConnectServer()
	if !result.IsSuccess {
		return result
	}

	// 发送登录包进行握手
	return f.InitializationOnConnect()
}

// InitializationOnConnect 连接成功后的初始化操作，发送登录包
func (f *FanucSeries0i) InitializationOnConnect() *common.OperateResult {
	// 发送Fanuc CNC登录包
	loginData := []byte{0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x01, 0x01, 0x00, 0x02, 0x00, 0x02}

	// 写入登录数据
	result := f.WriteToServer(loginData)
	if !result.IsSuccess {
		return common.NewFailedResult("发送登录包失败: "+result.Message, result.ErrorCode)
	}

	// 接收登录响应
	loginResponse := f.ReceiveByMessage(f.GetNewNetMessage())
	if !loginResponse.IsSuccess {
		return common.NewFailedResult("接收登录响应失败: "+loginResponse.Message, loginResponse.ErrorCode)
	}

	// 验证登录响应
	if len(loginResponse.Content) >= 10 {

		// todo
		// 检查响应头是否正确 (a0 a0 a0 a0 00 01 01 01)
		//if loginResponse.Content[0] == 0xa0 && loginResponse.Content[1] == 0xa0 &&
		//	loginResponse.Content[2] == 0xa0 && loginResponse.Content[3] == 0xa0 &&
		//	loginResponse.Content[4] == 0x00 && loginResponse.Content[5] == 0x01 &&
		//	loginResponse.Content[6] == 0x01 && loginResponse.Content[7] == 0x01 {
		//	return common.NewSuccessResult()
		//}

		return common.NewSuccessResult()

	}

	return common.NewFailedResult("登录失败，服务器响应无效", -1)
}

// ExtraOnDisconnect 断开连接前的额外操作
func (f *FanucSeries0i) ExtraOnDisconnect() *common.OperateResult {
	disconnectData, _ := hex.DecodeString("a0a0a0a00001020100000000")
	result := f.ReadFromCoreServer(disconnectData)
	return &result.OperateResult
}

// BuildReadSingle 构建单个读取请求（导出方法用于测试）
func (f *FanucSeries0i) BuildReadSingle(code uint16, a, b, c, d, e int32) []byte {
	return f.buildReadSingle(code, a, b, c, d, e)
}

// buildReadSingle 构建单个读取命令 - 基于C#实现
func (f *FanucSeries0i) buildReadSingle(code uint16, a, b, c, d, e int32) []byte {
	return f.buildReadMulti(0x01, code, a, b, c, d, e)
}

// buildReadSingle_ 构建单个读取命令 - 基于C#实现
func (f *FanucSeries0i) buildReadSingle_(code uint16, a, b, c, d, e uint32) []byte {
	return f.buildReadMulti_(0x01, code, a, b, c, d, e)
}

// buildReadMulti 构建多个读取命令 - 基于C#实现
func (f *FanucSeries0i) buildReadMulti(mode, code uint16, a, b, c, d, e int32) []byte {
	buffer := make([]byte, 28)
	f.ByteTransform.GetByteOrder().PutUint16(buffer[0:], uint16(len(buffer)))   // 长度
	f.ByteTransform.GetByteOrder().PutUint16(buffer[2:], mode)                  // 模式
	f.ByteTransform.GetByteOrder().PutUint16(buffer[4:], uint16(f.OperatePath)) // 操作路径信息
	f.ByteTransform.GetByteOrder().PutUint16(buffer[6:], code)                  // 功能码
	f.ByteTransform.GetByteOrder().PutUint32(buffer[8:], uint32(a))             // 参数a
	f.ByteTransform.GetByteOrder().PutUint32(buffer[12:], uint32(b))            // 参数b
	f.ByteTransform.GetByteOrder().PutUint32(buffer[16:], uint32(c))            // 参数c
	f.ByteTransform.GetByteOrder().PutUint32(buffer[20:], uint32(d))            // 参数d
	f.ByteTransform.GetByteOrder().PutUint32(buffer[24:], uint32(e))            // 参数e
	return buffer
}

// buildReadMulti_ 构建多个读取命令 - 基于C#实现
func (f *FanucSeries0i) buildReadMulti_(mode, code uint16, a, b, c, d, e uint32) []byte {
	buffer := make([]byte, 28)
	f.ByteTransform.GetByteOrder().PutUint16(buffer[0:], uint16(len(buffer)))   // 长度
	f.ByteTransform.GetByteOrder().PutUint16(buffer[2:], mode)                  // 模式
	f.ByteTransform.GetByteOrder().PutUint16(buffer[4:], uint16(f.OperatePath)) // 操作路径信息
	f.ByteTransform.GetByteOrder().PutUint16(buffer[6:], code)                  // 功能码
	f.ByteTransform.GetByteOrder().PutUint32(buffer[8:], uint32(a))             // 参数a
	f.ByteTransform.GetByteOrder().PutUint32(buffer[12:], uint32(b))            // 参数b
	f.ByteTransform.GetByteOrder().PutUint32(buffer[16:], uint32(c))            // 参数c
	f.ByteTransform.GetByteOrder().PutUint32(buffer[20:], uint32(d))            // 参数d
	f.ByteTransform.GetByteOrder().PutUint32(buffer[24:], uint32(e))            // 参数e
	return buffer
}

// BuildReadArray 构建批量读取命令（导出方法用于测试）
func (f *FanucSeries0i) BuildReadArray(commands ...[]byte) []byte {
	return f.buildReadArray(commands...)
}

// buildReadArray 构建批量读取命令 - 基于C#实现
func (f *FanucSeries0i) buildReadArray(commands ...[]byte) []byte {
	var buffer []byte

	// 消息头：a0 a0 a0 a0 00 01 21 01 00 1e
	header := []byte{0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x21, 0x01, 0x00, 0x1e}
	buffer = append(buffer, header...)

	// 命令数量
	commandCount := make([]byte, 2)
	f.ByteTransform.GetByteOrder().PutUint16(commandCount, uint16(len(commands)))
	buffer = append(buffer, commandCount...)

	// 添加所有命令
	for _, cmd := range commands {
		buffer = append(buffer, cmd...)
	}

	// 在第8-9字节设置内容长度（总长度-10字节头部）
	f.ByteTransform.GetByteOrder().PutUint16(buffer[8:10], uint16(len(buffer)-10))

	return buffer
}

// buildWriteSingle 创建写入byte[]数组的报文信息 - 基于C#实现
func (f *FanucSeries0i) buildWriteSingle(mode, code uint16, a, b, c, d int32, data []byte) []byte {
	buffer := make([]byte, 28+len(data))

	// 总长度
	f.ByteTransform.GetByteOrder().PutUint16(buffer[0:], uint16(len(buffer)))
	// 模式
	f.ByteTransform.GetByteOrder().PutUint16(buffer[2:], mode)
	// 操作路径
	f.ByteTransform.GetByteOrder().PutUint16(buffer[4:], uint16(f.OperatePath))
	// 功能码
	f.ByteTransform.GetByteOrder().PutUint16(buffer[6:], code)
	// 参数a
	f.ByteTransform.GetByteOrder().PutUint32(buffer[8:], uint32(a))
	// 参数b
	f.ByteTransform.GetByteOrder().PutUint32(buffer[12:], uint32(b))
	// 参数c
	f.ByteTransform.GetByteOrder().PutUint32(buffer[16:], uint32(c))
	// 参数d
	f.ByteTransform.GetByteOrder().PutUint32(buffer[20:], uint32(d))
	// 数据长度
	f.ByteTransform.GetByteOrder().PutUint32(buffer[24:], uint32(len(data)))

	// 拷贝数据
	if len(data) > 0 {
		copy(buffer[28:], data)
	}

	return buffer
}

// getFanucDouble 从字节数据中解析Fanuc格式的浮点数 - 基于C#实现
func (f *FanucSeries0i) getFanucDouble(content []byte, index int) float64 {
	return f.getFanucDoubleArray(content, index, 1)[0]
}

// getFanucDoubleArray 从字节数据中解析多个Fanuc格式的浮点数 - 基于C#实现
func (f *FanucSeries0i) getFanucDoubleArray(content []byte, index int, length int) []float64 {
	buffer := make([]float64, length)
	for i := 0; i < length; i++ {
		dataIndex := index + 8*i
		if dataIndex+8 > len(content) {
			buffer[i] = 0.0
			continue
		}

		// 读取数据部分（32位整数）
		data := int32(f.ByteTransform.GetByteOrder().Uint32(content[dataIndex:]))
		// 读取小数点位数（16位整数，在偏移6位置）
		decs := int16(f.ByteTransform.GetByteOrder().Uint16(content[dataIndex+6:]))

		if data == 0 {
			buffer[i] = 0.0
		} else {
			// 根据小数点位数计算实际值
			divisor := 1.0
			for j := int16(0); j < decs; j++ {
				divisor *= 10.0
			}
			buffer[i] = float64(data) / divisor
		}
	}
	return buffer
}

// createFromFanucDouble 将浮点数转换为Fanuc格式的字节数据 - 基于C#实现
func (f *FanucSeries0i) createFromFanucDouble(value float64) []byte {
	buffer := make([]byte, 8)
	// 将值放大1000倍转为整数
	integer := int32(value * 1000)
	f.ByteTransform.GetByteOrder().PutUint32(buffer[0:], uint32(integer))
	buffer[5] = 0x0A // 小数位标识
	buffer[7] = 0x03 // 小数位数为3
	return buffer
}

// buildWriteSingleDouble 创建写入double数组的报文信息 - 基于C#实现
func (f *FanucSeries0i) buildWriteSingleDouble(code uint16, a, b, c, d int32, data []float64) []byte {
	// 将double数组转换为字节数组
	buffer := make([]byte, len(data)*8)
	for i := 0; i < len(data); i++ {
		fanucBytes := f.createFromFanucDouble(data[i])
		copy(buffer[i*8:(i+1)*8], fanucBytes)
	}
	return f.buildWriteSingle(0x01, code, a, b, c, d, buffer)
}

// splitIntegerToArray 将整数分割为多个较小的整数数组 - 基于C#实现
func splitIntegerToArray(total, maxSize int) []int {
	if maxSize <= 0 {
		maxSize = 1
	}

	var result []int
	remaining := total

	for remaining > 0 {
		if remaining <= maxSize {
			result = append(result, remaining)
			break
		} else {
			result = append(result, maxSize)
			remaining -= maxSize
		}
	}

	return result
}

// extraContentArray 解析多个响应内容 - 基于C#实现
func (f *FanucSeries0i) extraContentArray(content []byte) [][]byte {
	var list [][]byte
	if len(content) < 2 {
		return list
	}

	count := int(f.ByteTransform.GetByteOrder().Uint16(content[0:2]))
	index := 2

	for i := 0; i < count && index < len(content); i++ {
		if index+2 > len(content) {
			break
		}

		length := int(f.ByteTransform.GetByteOrder().Uint16(content[index : index+2]))
		if length < 6 && len(list) > 0 {
			index -= 2
			if index+2 > len(content) {
				break
			}
			length = int(f.ByteTransform.GetByteOrder().Uint16(content[index:index+2])) + 2
		}

		if length+index > len(content) {
			length = len(content) - index
		}

		if index+2 < len(content) && length > 2 {
			endPos := index + length
			if endPos > len(content) {
				endPos = len(content)
			}
			list = append(list, content[index+2:endPos])
		}
		index += length
	}
	return list
}

// checkSingleResultLeagle 检查单个结果的合法性 - 基于C#实现
func (f *FanucSeries0i) checkSingleResultLeagle(result []byte) *common.OperateResult {
	if len(result) < 8 {
		return common.NewFailedResult("响应数据长度不足", -1)
	}

	status := int(f.ByteTransform.GetByteOrder().Uint16(result[6:8]))
	if status != 0x00 {
		return common.NewFailedResult(fmt.Sprintf("CNC返回错误状态: %d", status), status)
	}
	return common.NewSuccessResult()
}

// ReadSystemInfo 读取系统信息
/*func (f *FanucSeries0i) ReadSystemInfo() *common.OperateResultWithData[*FanucSysInfo] {
	if f.FanucSysInfo != nil {
		return common.NewSuccessResultWithData(f.FanucSysInfo)
	}

	// 构建读取系统信息的请求 - 基于C#实现，读取多个系统状态
	request := f.buildReadArray(
		f.buildReadSingle(0x19, 0, 0, 0, 0, 0), // 工作模式
		f.buildReadSingle(0xE1, 0, 0, 0, 0, 0), // TM模式
		f.buildReadSingle(0x98, 0, 0, 0, 0, 0), // 其他状态
	)
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*FanucSysInfo](read.Message, read.ErrorCode)
	}

	// 解析多个响应内容 - 基于C#实现
	contentArray := f.extraContentArray(read.Content)
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[*FanucSysInfo]("响应内容为空", -1)
	}

	// 检查第一个响应的合法性
	checkResult := f.checkSingleResultLeagle(contentArray[0])
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[*FanucSysInfo](checkResult.Message, checkResult.ErrorCode)
	}

	// 解析系统信息
	sysInfo := &FanucSysInfo{}
	err := sysInfo.LoadFromCNCResponse(contentArray)
	if err != nil {
		return common.NewFailedResultWithData[*FanucSysInfo]("解析系统信息失败: "+err.Error(), -1)
	}

	f.FanucSysInfo = sysInfo
	return common.NewSuccessResultWithData(sysInfo)
}
*/

// ReadCurrentStatus 读取当前状态信息
func (f *FanucSeries0i) ReadCurrentStatus() *common.OperateResultWithData[*SysStatusInfo] {
	// 构建读取系统信息的请求 - 基于C#实现，读取多个系统状态
	request := f.buildReadArray(
		f.buildReadSingle(0x19, 0, 0, 0, 0, 0), // 工作模式
		f.buildReadSingle(0xE1, 0, 0, 0, 0, 0), // TM模式
		f.buildReadSingle(0x98, 0, 0, 0, 0, 0), // 其他状态
	)
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SysStatusInfo](read.Message, read.ErrorCode)
	}

	fmt.Printf("recive: ")
	for _, b := range read.Content {
		fmt.Printf("%02X ", b)
	}
	fmt.Println()

	// 解析状态信息
	statusInfo := &SysStatusInfo{}
	err := statusInfo.LoadFromBytes(nil)
	if err != nil {
		return common.NewFailedResultWithData[*SysStatusInfo]("解析状态信息失败: "+err.Error(), -1)
	}

	return common.NewSuccessResultWithData(statusInfo)
}

// ReadCurrentAlarm 读取当前报警信息
func (f *FanucSeries0i) ReadCurrentAlarm() *common.OperateResultWithData[*SysAlarm] {
	// 构建读取报警信息的请求（功能码0x26）
	//request := f.buildReadArray(f.buildReadSingle(0x26, 0, 0, 10, 0, 0))
	// A0 A0 A0 A0 00 01 21 01 00 1E 00 01 00 1C 00 01 00 01 00 23 FF FF FF FF 00 00 00 0A 00 00 00 02 00 00 00 40 00 00 00 00
	// 因为无法写入0xffffffff，所以单独写的方法buildReadSingle_，其实不需要，用原来的方法写-1就行
	//request := f.buildReadArray(f.buildReadSingle_(0x23, 0xffffffff, 0x0a, 0x02, 0x40, 0))
	request := f.buildReadArray(f.buildReadSingle(0x23, -1, 0x0a, 0x02, 0x40, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SysAlarm](read.Message, read.ErrorCode)
	}

	// 解析报警信息
	alarm := &SysAlarm{}
	err := alarm.LoadFromBytes(read.Content, 20)
	if err != nil {
		return common.NewFailedResultWithData[*SysAlarm]("解析报警信息失败: "+err.Error(), -1)
	}

	return common.NewSuccessResultWithData(alarm)
}

// ReadCurrentCoordinates 读取当前坐标信息
/*func (f *FanucSeries0i) ReadCurrentCoordinates() *common.OperateResultWithData[*SysAllCoors] {
	// 先获取系统信息以确定轴数
	sysInfoResult := f.ReadSystemInfo()
	if !sysInfoResult.IsSuccess {
		return common.NewFailedResultWithData[*SysAllCoors](sysInfoResult.Message, sysInfoResult.ErrorCode)
	}

	axisCount := sysInfoResult.Content.AxisCount
	if axisCount <= 0 {
		axisCount = 3 // 默认3轴
	}

	// 构建读取坐标信息的请求（功能码0x30）
	request := f.buildReadArray(f.buildReadSingle(0x30, 0, 0, int32(axisCount-1), 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SysAllCoors](read.Message, read.ErrorCode)
	}

	// 解析坐标信息
	coords := &SysAllCoors{}
	err := coords.LoadFromBytes(read.Content, 0, axisCount)
	if err != nil {
		return common.NewFailedResultWithData[*SysAllCoors]("解析坐标信息失败: "+err.Error(), -1)
	}

	return common.NewSuccessResultWithData(coords)
}
*/

// ReadToolInfo 读取刀具信息
// toolNumber: 刀具号，从1开始
/*func (f *FanucSeries0i) ReadToolInfo(toolNumber int16) *common.OperateResultWithData[*CutterInfo] {
	if toolNumber < 1 {
		return common.NewFailedResultWithData[*CutterInfo]("刀具号必须大于0", -1)
	}

	// 构建读取刀具信息的请求（功能码0x32）
	//request := f.buildReadArray(f.buildReadSingle(0x32, 0, int32(toolNumber-1), int32(toolNumber-1), 0, 0))
	//request := f.buildReadArray(f.buildReadSingle(0x8b, int32(toolNumber), int32(toolNumber), 0, 0, 0))
	request := f.buildReadArray(f.buildReadSingle(0x4d, 2, 1, 2, 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*CutterInfo](read.Message, read.ErrorCode)
	}

	// 解析刀具信息
	toolInfo := &CutterInfo{}
	err := toolInfo.LoadFromBytes(read.Content, 0)
	if err != nil {
		return common.NewFailedResultWithData[*CutterInfo]("解析刀具信息失败: "+err.Error(), -1)
	}

	return common.NewSuccessResultWithData(toolInfo)
}
*/

// ReadAllToolInfo 读取所有刀具信息
/*func (f *FanucSeries0i) ReadAllToolInfo() *common.OperateResultWithData[[]*CutterInfo] {
	// 先获取系统信息以确定刀具数
	sysInfoResult := f.ReadSystemInfo()
	if !sysInfoResult.IsSuccess {
		return common.NewFailedResultWithData[[]*CutterInfo](sysInfoResult.Message, sysInfoResult.ErrorCode)
	}

	toolCount := sysInfoResult.Content.ToolCount
	if toolCount <= 0 {
		toolCount = 20 // 默认20把刀具
	}

	var tools []*CutterInfo

	// 逐个读取刀具信息
	for i := int16(1); i <= int16(toolCount); i++ {
		toolResult := f.ReadToolInfo(i)
		if toolResult.IsSuccess {
			tools = append(tools, toolResult.Content)
		}
	}

	return common.NewSuccessResultWithData(tools)
}
*/

// ReadCurrentProgram 读取当前程序信息
func (f *FanucSeries0i) ReadCurrentProgram() *common.OperateResultWithData[string] {
	// 构建读取程序信息的请求（功能码0x05）
	//request := f.buildReadArray(f.buildReadSingle(0x05, 0, 0, 0, 0, 0))
	request := f.buildReadArray(f.buildReadSingle(0x20, 0x0594, 0, 0, 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[string](read.Message, read.ErrorCode)
	}

	// 解析程序名称
	if len(read.Content) >= 32 {
		programName := strings.Trim(string(read.Content[:32]), "\x00")
		return common.NewSuccessResultWithData(programName)
	}

	return common.NewFailedResultWithData[string]("程序信息解析失败", -1)
}

// ReadSystemInfo 读取机床系统信息
func (f *FanucSeries0i) ReadSystemInfo() *common.OperateResultWithData[*FanucSysInfo] {
	// 构建读取系统信息的请求（固定字节命令，对应 Java 的 HexString）
	cmd := []byte{
		0xa0, 0xa0, 0xa0, 0xa0, 0x00, 0x01, 0x21, 0x01,
		0x00, 0x1e, 0x00, 0x01, 0x00, 0x1c, 0x00, 0x01,
		0x00, 0x01, 0x00, 0x18, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}

	// 发送请求
	read := f.ReadFromCoreServer(cmd)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*FanucSysInfo](read.Message, read.ErrorCode)
	}

	// 解析系统信息
	sysInfo := &FanucSysInfo{}
	if err := sysInfo.LoadFromBytes(read.Content); err != nil {
		return common.NewFailedResultWithData[*FanucSysInfo](err.Error(), -1)
	}

	return common.NewSuccessResultWithData(sysInfo)
}

// ReadProgramList 读取程序列表
func (f *FanucSeries0i) ReadProgramList() *common.OperateResultWithData[[]string] {
	// 构建读取程序列表的请求（功能码0x06）
	//request := f.buildReadArray(f.buildReadSingle(0x06, 0, 0, 99, 0, 0)) // 读取前100个程序
	request := f.buildReadArray(f.buildReadSingle(0x06, 0x01, 0x13, 0, 0, 0)) // 读取前100个程序
	checkRequest := f.buildReadArray(f.buildReadSingle(0x06, 0x1A0B, 0x13, 0, 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]string](read.Message, read.ErrorCode)
	}

	checkRead := f.ReadFromCoreServer(checkRequest)
	if !checkRead.IsSuccess {
		return common.NewFailedResultWithData[[]string](checkRead.Message, checkRead.ErrorCode)
	}

	// 解析程序列表
	var programs []string
	if len(read.Content) > 0 {
		// 每个程序名32字节
		programCount := len(read.Content) / 32
		for i := 0; i < programCount; i++ {
			start := i * 32
			end := start + 32
			if end <= len(read.Content) {
				programName := strings.Trim(string(read.Content[start:end]), "\x00")
				if programName != "" {
					programs = append(programs, programName)
				}
			}
		}
	}

	return common.NewSuccessResultWithData(programs)
}

// ReadModalData 读取模态信息（G代码、M代码等）
func (f *FanucSeries0i) ReadModalData() *common.OperateResultWithData[map[string]string] {
	// 构建读取模态信息的请求（功能码0x20）
	request := f.buildReadArray(f.buildReadSingle(0x20, 0, 0, 20, 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[map[string]string](read.Message, read.ErrorCode)
	}

	// 解析模态信息
	modalData := make(map[string]string)

	if len(read.Content) >= 80 { // 至少需要80字节来解析基本模态信息
		// 简化的模态信息解析
		modalData["G01"] = fmt.Sprintf("G%02d", f.ByteTransform.GetByteOrder().Uint16(read.Content[0:2]))
		modalData["G02"] = fmt.Sprintf("G%02d", f.ByteTransform.GetByteOrder().Uint16(read.Content[2:4]))
		modalData["G03"] = fmt.Sprintf("G%02d", f.ByteTransform.GetByteOrder().Uint16(read.Content[4:6]))
		modalData["M01"] = fmt.Sprintf("M%02d", f.ByteTransform.GetByteOrder().Uint16(read.Content[6:8]))
		modalData["T"] = fmt.Sprintf("T%02d", f.ByteTransform.GetByteOrder().Uint16(read.Content[8:10]))
		modalData["S"] = strconv.Itoa(int(f.ByteTransform.GetByteOrder().Uint16(read.Content[10:12])))
		modalData["F"] = strconv.Itoa(int(f.ByteTransform.GetByteOrder().Uint16(read.Content[12:14])))
	}

	return common.NewSuccessResultWithData(modalData)
}

// ReadParameterValue 读取参数值
// paramNumber: 参数号
func (f *FanucSeries0i) ReadParameterValue(paramNumber int16) *common.OperateResultWithData[int32] {
	if paramNumber < 0 {
		return common.NewFailedResultWithData[int32]("参数号不能为负数", -1)
	}

	// 构建读取参数的请求（功能码0x12）
	request := f.buildReadArray(f.buildReadSingle(0x12, 0, int32(paramNumber>>8), int32(paramNumber&0xFF), 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int32](read.Message, read.ErrorCode)
	}

	// 解析参数值
	if len(read.Content) >= 4 {
		value := int32(f.ByteTransform.GetByteOrder().Uint32(read.Content[:4]))
		return common.NewSuccessResultWithData(value)
	}

	return common.NewFailedResultWithData[int32]("参数值解析失败", -1)
}

// WriteParameterValue 写入参数值
// paramNumber: 参数号
// value: 参数值
func (f *FanucSeries0i) WriteParameterValue(paramNumber int16, value int32) *common.OperateResult {
	if paramNumber < 0 {
		return common.NewFailedResult("参数号不能为负数", -1)
	}

	// 构建写入参数的请求
	request := make([]byte, 16) // 8字节头部 + 8字节数据

	// 设置头部
	request[0] = 0x13                     // 写入参数功能码
	request[1] = 0x00                     // 数据类型
	request[2] = byte(paramNumber >> 8)   // 参数号高字节
	request[3] = byte(paramNumber & 0xFF) // 参数号低字节
	request[4] = 0x00                     // 路径
	request[5] = 0x00                     // 保留
	f.ByteTransform.GetByteOrder().PutUint16(request[6:8], uint16(f.OperatePath))

	// 设置参数值
	f.ByteTransform.GetByteOrder().PutUint32(request[8:12], uint32(value))

	// 发送请求
	fullRequest := f.buildReadArray(request[8:]) // 只发送数据部分
	read := f.ReadFromCoreServer(fullRequest)
	if !read.IsSuccess {
		return &read.OperateResult
	}

	// 检查响应
	if len(read.Content) > 0 && read.Content[0] == 0x00 {
		return common.NewSuccessResult()
	}

	return common.NewFailedResult("写入参数失败", -1)
}

// ReadLanguage 读取系统语言设置，用于自动匹配文本编码
func (f *FanucSeries0i) ReadLanguage() *common.OperateResultWithData[string] {
	// 构建读取语言设置的请求（功能码0x19）
	//request := f.buildReadArray(f.buildReadSingle(0x19, 0, 0, 0, 0, 0))
	request := f.buildReadArray(f.buildReadSingle(0x8d, 0x0CD1, 0x0CD1, 0, 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[string](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[string]("响应内容为空", -1)
	}

	block0 := contentArray[0]

	// 安全检查
	check := func(b []byte, need int) bool { return len(b) >= need }

	var code uint16
	if check(block0, 25) {
		code = f.ByteTransform.GetByteOrder().Uint16(block0[24:26])
	}

	var language string
	var encoding string

	switch code {
	case 0:
		language = "英语"
		encoding = "utf-8"
	case 1:
		language = "日语"
		encoding = "shift_jis"
	case 2:
		language = "德语"
		encoding = "utf-8"
	case 3:
		language = "法语"
		encoding = "utf-8"
	case 4:
		language = "中文繁体"
		encoding = "gb2312"
	case 6:
		language = "韩语"
		encoding = "utf-8"
	case 15:
		language = "中文简体"
		encoding = "gb2312"
	case 16:
		language = "俄语"
		encoding = "utf-8"
	case 17:
		language = "土耳其语"
		encoding = "utf-8"
	default:
		language = "Unknown"
		encoding = "utf-8"
	}

	// 自动设置文本编码
	f.TextEncoding = encoding

	return common.NewSuccessResultWithData(fmt.Sprintf("%s", language))
}

// ReadData 从指定的寄存器中读取原始字节数据，需要传入寄存器代码，起始地址，结束地址
// To read original byte data from the specified register, you need to pass in the code of the register, the starting address, and the ending address
// code: 寄存器代码
// start: 起始地址
// end: 结束地址
func (f *FanucSeries0i) ReadData(code, start, end int) *common.OperateResultWithData[[]byte] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadMulti(0x02, 0x8001, int32(start), int32(end), int32(code), 0, 0))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]byte](read.Message, read.ErrorCode)
	}

	// 跳过前10个字节的头部信息
	if len(read.Content) < 10 {
		return common.NewFailedResultWithData[[]byte]("响应数据长度不足", -1)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]byte]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]byte](checkResult.Message, checkResult.ErrorCode)
	}

	// 提取数据长度和实际数据
	if len(result) < 14 {
		return common.NewFailedResultWithData[[]byte]("结果数据长度不足", -1)
	}

	length := int(f.ByteTransform.GetByteOrder().Uint16(result[12:14]))
	if 14+length > len(result) {
		length = len(result) - 14
	}

	return common.NewSuccessResultWithData(result[14 : 14+length])
}

// WriteData 将原始字节的数据写入到指定的寄存器里，需要传入寄存器的代码，起始地址，原始的字节数据信息
// To write the original byte data into the specified register, you need to pass in the code of the register, the starting address, and the original byte data information
// code: 寄存器代码
// start: 起始的地址
// data: 等待写入的原始字节数据
func (f *FanucSeries0i) WriteData(code, start int, data []byte) *common.OperateResult {
	if data == nil {
		data = []byte{}
	}

	// 构建写入命令 - 基于C#实现
	request := f.buildReadArray(f.buildWriteSingle(0x02, 0x8002, int32(start), int32(start+len(data)-1), int32(code), 0, data))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return &read.OperateResult
	}

	// 跳过前10个字节的头部信息
	if len(read.Content) < 10 {
		return common.NewFailedResult("响应数据长度不足", -1)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResult("响应内容为空", -1)
	}

	// 检查结果的合法性
	return f.checkSingleResultLeagle(contentArray[0])
}

// ReadPMCData 读取PMC数据，需要传入起始地址和结束地址，返回byte[]数据信息
// To read PMC data, you need to pass in the start address and length, and return byte[] data information
// address: 起始地址，地址支持，G,F,Y,X,A,R,T,K,C,D,E 地址，例如 G5
// length: 长度信息
func (f *FanucSeries0i) ReadPMCData(address string, length uint16) *common.OperateResultWithData[[]byte] {
	// 解析PMC地址 - 基于C#实现
	pmcResult := ParseFanucPMCAddress(address, length)
	if !pmcResult.IsSuccess {
		return common.NewFailedResultWithData[[]byte](pmcResult.Message, pmcResult.ErrorCode)
	}

	// 调用ReadData方法
	return f.ReadData(pmcResult.Content.DataCode, pmcResult.Content.AddressStart, pmcResult.Content.AddressEnd)
}

// WritePMCData 写入PMC数据，需要传入起始地址和，以及等待写入的byte[]数据信息
// To write PMC data, you need to pass in the start address, as well as the byte[] data information waiting to be written
// address: 起始地址，地址支持，G,F,Y,X,A,R,T,K,C,D,E 地址，例如 G5
// value: 等待写入的原始字节数据
func (f *FanucSeries0i) WritePMCData(address string, value []byte) *common.OperateResult {
	// 解析PMC地址 - 基于C#实现
	pmcResult := ParseFanucPMCAddress(address, 1)
	if !pmcResult.IsSuccess {
		return common.NewFailedResult(pmcResult.Message, pmcResult.ErrorCode)
	}

	// 调用WriteData方法
	return f.WriteData(pmcResult.Content.DataCode, pmcResult.Content.AddressStart, value)
}

// ReadSysInfo 读取系统信息
/*func (f *FanucSeries0i) ReadSysInfo() *common.OperateResultWithData[*FanucSysInfo] {
	if f.FanucSysInfo == nil {
		return common.NewFailedResultWithData[*FanucSysInfo]("必须先连接设备", -1)
	}
	return common.NewSuccessResultWithData(f.FanucSysInfo)
}*/

// ReadSpindleSpeedAndFeedRate 主轴转速及进给倍率
// Spindle speed and feedRate override
func (f *FanucSeries0i) ReadSpindleSpeedAndFeedRate() *common.OperateResultWithData[*SpindleSpeedAndFeedRate] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(
		f.buildReadSingle(0xA4, 3, 0, 0, 0, 0),
		f.buildReadSingle(0x8A, 1, 0, 0, 0, 0),
		f.buildReadSingle(0x88, 3, 0, 0, 0, 0),
		f.buildReadSingle(0x88, 4, 0, 0, 0, 0),
		f.buildReadSingle(0x24, 0, 0, 0, 0, 0),
		f.buildReadSingle(0x25, 0, 0, 0, 0, 0),
		f.buildReadSingle(0xA4, 3, 0, 0, 0, 0),
	)

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SpindleSpeedAndFeedRate](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) < 6 {
		return common.NewFailedResultWithData[*SpindleSpeedAndFeedRate]("响应数据不足", -1)
	}

	// 提取主轴转速和进给速度
	spindleSpeed := f.getFanucDouble(contentArray[5], 14)
	feedRate := f.getFanucDouble(contentArray[4], 14)

	spindleSpeedAndFeedRate := new(SpindleSpeedAndFeedRate)
	spindleSpeedAndFeedRate.SpindleSpeed = spindleSpeed
	spindleSpeedAndFeedRate.FeedRate = feedRate
	return common.NewSuccessResultWithData(spindleSpeedAndFeedRate)
}

// ReadFeedRate 读取进给倍率
// Read feedRate override
func (f *FanucSeries0i) ReadFeedRate() *common.OperateResultWithData[int] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadMulti(0x02, 0x8001, 12, 13, 0, 1, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 16 {
		return common.NewFailedResultWithData[int]("结果数据长度不足", -1)
	}

	// 计算进给倍率
	rawValue := f.ByteTransform.GetByteOrder().Uint16(result[14:16])
	feedRate := 100 - (int(rawValue) - 155)

	return common.NewSuccessResultWithData(feedRate)
}

// ReadSpindleRate 读取主轴倍率
// Read spindle override
func (f *FanucSeries0i) ReadSpindleRate() *common.OperateResultWithData[int] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadMulti(0x02, 0x8001, 30, 31, 0, 1, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 16 {
		return common.NewFailedResultWithData[int]("结果数据长度不足", -1)
	}

	// 计算主轴倍率 注释的是ai写的，错了，对照源码后修改
	//rawValue := f.ByteTransform.GetByteOrder().Uint16(result[14:16])
	//spindleRate := 100 - (int(rawValue) - 155)

	rawValue := f.ByteTransform.GetByteOrder().Uint16(result[14:16])
	spindleRate := int(rawValue)

	return common.NewSuccessResultWithData(spindleRate)
}

// ReadSystemProgramCurrent 读取程序名和行号
// Read current system program
/*func (f *FanucSeries0i) ReadSystemProgramCurrent() *common.OperateResultWithData[struct {
	ProgramName string `json:"program_name"`
	LineNumber  int    `json:"line_number"`
}] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0xCF, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[struct {
			ProgramName string `json:"program_name"`
			LineNumber  int    `json:"line_number"`
		}](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[struct {
			ProgramName string `json:"program_name"`
			LineNumber  int    `json:"line_number"`
		}]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[struct {
			ProgramName string `json:"program_name"`
			LineNumber  int    `json:"line_number"`
		}](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 20 {
		return common.NewFailedResultWithData[struct {
			ProgramName string `json:"program_name"`
			LineNumber  int    `json:"line_number"`
		}]("结果数据长度不足", -1)
	}

	// 解析程序名和行号
	programName := strings.Trim(string(result[8:20]), "\x00")
	lineNumber := int(f.ByteTransform.GetByteOrder().Uint32(result[20:24]))

	return common.NewSuccessResultWithData(struct {
		ProgramName string `json:"program_name"`
		LineNumber  int    `json:"line_number"`
	}{
		ProgramName: programName,
		LineNumber:  lineNumber,
	})
}*/

// ReadSystemProgramCurrent 读取程序名和行号
// Read current system program
func (f *FanucSeries0i) ReadSystemProgramCurrent() *common.OperateResultWithData[*ProgramInfo] {
	// 构建读取命令
	request := f.buildReadArray(f.buildReadSingle(0xCF, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*ProgramInfo](read.Message, read.ErrorCode)
	}

	// 去掉前10字节
	if len(read.Content) <= 10 {
		return common.NewFailedResultWithData[*ProgramInfo]("响应内容长度不足", -1)
	}
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[*ProgramInfo]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[*ProgramInfo](checkResult.Message, checkResult.ErrorCode)
	}

	// 数据长度检查（Java 读取偏移 14 + 4，偏移 18 + 36 = 至少54字节）
	if len(result) < 54 {
		return common.NewFailedResultWithData[*ProgramInfo]("结果数据长度不足", -1)
	}

	// 解析行号
	lineNumber := int(f.ByteTransform.GetByteOrder().Uint32(result[14:18]))

	// 解析程序名（36字节，去掉尾部0）
	programNameBytes := result[18 : 18+36]
	programName := strings.TrimRight(string(programNameBytes), "\x00")

	programInfo := new(ProgramInfo)
	programInfo.ProgramName = programName
	programInfo.LineNumber = lineNumber

	return common.NewSuccessResultWithData(programInfo)
}

// ReadProgramNumber 读取程序号
// Read program number
/*func (f *FanucSeries0i) ReadProgramNumber() *common.OperateResultWithData[int] {
	// 构建读取命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x1C, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 16 {
		return common.NewFailedResultWithData[int]("结果数据长度不足", -1)
	}

	// 提取程序号
	programNumber := int(f.ByteTransform.GetByteOrder().Uint32(result[8:12]))

	return common.NewSuccessResultWithData(programNumber)
}*/

// ReadProgramNumber 读取程序号
// Read program number
func (f *FanucSeries0i) ReadProgramNumber() *common.OperateResultWithData[int] {
	// 构建读取命令
	request := f.buildReadArray(f.buildReadSingle(0x1C, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}

	// 去掉前10字节
	if len(read.Content) <= 10 {
		return common.NewFailedResultWithData[int]("响应内容长度不足", -1)
	}
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int](checkResult.Message, checkResult.ErrorCode)
	}

	// 长度检查
	if len(result) < 18 { // 偏移14+4字节
		return common.NewFailedResultWithData[int]("结果数据长度不足", -1)
	}

	// 提取程序号（偏移14）
	programNumber := int(f.ByteTransform.GetByteOrder().Uint32(result[14:18]))

	return common.NewSuccessResultWithData(programNumber)
}

// ReadCurrentProduceCount 读取当前已加工的零件数量
// Read the current number of processed parts
// @return 已经加工的零件数量
func (f *FanucSeries0i) ReadCurrentProduceCount() *common.OperateResultWithData[int] {
	read := f.ReadSystemMacroValue(3901)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}
	return common.NewSuccessResultWithData(int(read.Content))
}

// ReadExpectProduceCount 读取期望加工的零件数量
// Read the expected number of processed parts
// @return 期望的加工的零件数量
func (f *FanucSeries0i) ReadExpectProduceCount() *common.OperateResultWithData[int] {
	read := f.ReadSystemMacroValue(3902)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}
	return common.NewSuccessResultWithData(int(read.Content))
}

// ReadOperatorMessage 读取机床的操作信息
// Read machine operation information
// @return 操作信息列表
func (f *FanucSeries0i) ReadOperatorMessage() *common.OperateResultWithData[[]*FanucOperatorMessage] {
	// 构建读取命令
	request := f.buildReadArray(f.buildReadSingle(0x34, 0, 0, 0, 0, 0))

	// 发送请求
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]*FanucOperatorMessage](read.Message, read.ErrorCode)
	}

	// 跳过前10字节
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]*FanucOperatorMessage]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 校验合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]*FanucOperatorMessage](checkResult.Message, checkResult.ErrorCode)
	}

	// 开始解析操作信息
	var list []*FanucOperatorMessage
	index := 12
	for {
		if index+2 > len(result) {
			break
		}
		length := int(f.ByteTransform.GetByteOrder().Uint16(result[index : index+2]))
		index += 2
		if index+length > len(result) {
			break
		}

		// 取出中间的 buffer
		buffer := result[index : index+length]
		msg := f.createOperatorMessage(buffer)
		list = append(list, msg)

		index += length
		if index >= len(result) {
			break
		}
	}

	return common.NewSuccessResultWithData(list)
}

// createOperatorMessage 根据字节流创建操作信息对象（等价于 Java 的 CreateMessage）
func (f *FanucSeries0i) createOperatorMessage(buffer []byte) *FanucOperatorMessage {
	msg := &FanucOperatorMessage{}

	if len(buffer) >= 4 {
		msg.Number = int16(f.ByteTransform.GetByteOrder().Uint16(buffer[2:4]))
	}
	if len(buffer) >= 8 {
		msg.Type = int16(f.ByteTransform.GetByteOrder().Uint16(buffer[6:8]))
	}
	if len(buffer) >= 12 {
		length := int(f.ByteTransform.GetByteOrder().Uint16(buffer[10:12]))
		start := 12
		end := start + length
		if end > len(buffer) {
			end = len(buffer)
		}
		msg.Data = strings.TrimSpace(decodeString(buffer[start:end], "GBK"))
	}

	return msg
}

// ReadSystemMacroValue 读取宏变量，可以用来读取刀具号
// Read macro variable, can be used to read tool number
// number: 宏变量地址
func (f *FanucSeries0i) ReadSystemMacroValue(number int) *common.OperateResultWithData[float64] {
	result := f.ReadSystemMacroValueArray(number, 1)
	if !result.IsSuccess {
		return common.NewFailedResultWithData[float64](result.Message, result.ErrorCode)
	}
	if len(result.Content) == 0 {
		return common.NewFailedResultWithData[float64]("返回数据为空", -1)
	}
	return common.NewSuccessResultWithData(result.Content[0])
}

// ReadSystemMacroValueArray 读取宏变量数组，可以用来读取刀具号
// Read macro variable array, can be used to read tool number
// number: 宏变量地址
// length: 读取的长度信息
func (f *FanucSeries0i) ReadSystemMacroValueArray(number, length int) *common.OperateResultWithData[[]float64] {
	// 拆分5个5个读 - 基于C#实现
	lenArray := splitIntegerToArray(length, 5)
	index := number
	var result []byte

	for i := 0; i < len(lenArray); i++ {
		// 构建读取命令
		request := f.buildReadArray(f.buildReadSingle(0x15, int32(index), int32(index+lenArray[i]-1), 0, 0, 0))
		read := f.ReadFromCoreServer(request)
		if !read.IsSuccess {
			return common.NewFailedResultWithData[[]float64](read.Message, read.ErrorCode)
		}

		// 解析响应数据
		contentArray := f.extraContentArray(read.Content[10:])
		if len(contentArray) == 0 {
			return common.NewFailedResultWithData[[]float64]("响应内容为空", -1)
		}

		// 检查结果合法性
		checkResult := f.checkSingleResultLeagle(contentArray[0])
		if !checkResult.IsSuccess {
			return common.NewFailedResultWithData[[]float64](checkResult.Message, checkResult.ErrorCode)
		}

		// 提取数据部分（跳过前14字节的头部）
		if len(contentArray[0]) > 14 {
			result = append(result, contentArray[0][14:]...)
		}

		index += lenArray[i]
	}

	// 解析Fanuc格式的浮点数据
	values := f.getFanucDoubleArray(result, 0, length)

	return common.NewSuccessResultWithData(values)
}

// WriteSystemMacroValue 写宏变量，需要指定地址及写入的数据
// Write macro variable, need to specify the address and write data
// number: 地址
// values: 数据值
func (f *FanucSeries0i) WriteSystemMacroValue(number int, values []float64) *common.OperateResult {
	// 构建写入命令 - 基于C#实现
	request := f.buildReadArray(f.buildWriteSingleDouble(0x16, int32(number), int32(number+len(values)-1), 0, 0, values))
	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return &read.OperateResult
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResult("响应内容为空", -1)
	}

	// 检查结果的合法性
	return f.checkSingleResultLeagle(contentArray[0])
}

// WriteCutterLengthShapeOffset 根据刀具号写入长度形状补偿，刀具号为1-24
// Write length shape compensation according to the tool number, the tool number is 1-24
// cutter: 刀具号，范围为1-24
// offset: 补偿值
func (f *FanucSeries0i) WriteCutterLengthShapeOffset(cutter int, offset float64) *common.OperateResult {
	return f.WriteSystemMacroValue(11000+cutter, []float64{offset})
}

// WriteCutterLengthWearOffset 根据刀具号写入长度磨损补偿，刀具号为1-24
// Write length wear compensation according to the tool number, the tool number is 1-24
// cutter: 刀具号，范围为1-24
// offset: 补偿值
func (f *FanucSeries0i) WriteCutterLengthWearOffset(cutter int, offset float64) *common.OperateResult {
	return f.WriteSystemMacroValue(10000+cutter, []float64{offset})
}

// WriteCutterRadiusShapeOffset 根据刀具号写入半径形状补偿，刀具号为1-24
// Write radius shape compensation according to the tool number, the tool number is 1-24
// cutter: 刀具号，范围为1-24
// offset: 补偿值
func (f *FanucSeries0i) WriteCutterRadiusShapeOffset(cutter int, offset float64) *common.OperateResult {
	return f.WriteSystemMacroValue(13000+cutter, []float64{offset})
}

// WriteCutterRadiusWearOffset 根据刀具号写入半径磨损补偿，刀具号为1-24
// Write radius wear compensation according to the tool number, the tool number is 1-24
// cutter: 刀具号，范围为1-24
// offset: 补偿值
func (f *FanucSeries0i) WriteCutterRadiusWearOffset(cutter int, offset float64) *common.OperateResult {
	return f.WriteSystemMacroValue(12000+cutter, []float64{offset})
}

// ReadFanucAxisLoad 读取轴负载信息
func (f *FanucSeries0i) ReadFanucAxisLoad() *common.OperateResultWithData[[]float64] {
	// 构建读取轴负载的命令 - 基于C#实现
	request := f.buildReadArray(
		f.buildReadSingle(0xA4, 2, 0, 0, 0, 0),
		f.buildReadSingle(0x89, 0, 0, 0, 0, 0),
		f.buildReadSingle(0x56, 1, 0, 0, 0, 0),
		f.buildReadSingle(0xA4, 2, 0, 0, 0, 0),
	)

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]float64](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) < 3 {
		return common.NewFailedResultWithData[[]float64]("响应数据不足", -1)
	}

	// 获取轴数量
	axisCount := 3 // 默认3轴，可以从系统信息中获取
	if f.FanucSysInfo != nil {
		axisCount = f.FanucSysInfo.Axes
	}

	// 解析轴负载数据
	axisLoads := f.getFanucDoubleArray(contentArray[2], 14, axisCount)

	return common.NewSuccessResultWithData(axisLoads)
}

// ReadSpindleLoad 读取主轴负载
func (f *FanucSeries0i) ReadSpindleLoad() *common.OperateResultWithData[float64] {
	// 构建读取主轴负载的命令 - 基于C#实现
	request := f.buildReadArray(
		f.buildReadSingle(0x40, 4, -1, 0, 0, 0),
		f.buildReadSingle(0x40, 5, -1, 0, 0, 0),
		f.buildReadSingle(0x8A, 0, 0, 0, 0, 0),
	)

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[float64](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) < 1 {
		return common.NewFailedResultWithData[float64]("响应数据不足", -1)
	}

	// 检查第一个响应的长度
	if len(contentArray[0]) < 18 {
		return common.NewFailedResultWithData[float64]("主轴负载数据长度不足", -1)
	}

	// 解析主轴负载
	spindleLoad := f.getFanucDouble(contentArray[0], 14)

	return common.NewSuccessResultWithData(spindleLoad)
}

// ReadSysAllCoors 读取所有坐标系信息
func (f *FanucSeries0i) ReadSysAllCoors() *common.OperateResultWithData[*SysAllCoors] {
	// 先获取轴数信息
	axisCount := 3 // 默认3轴
	if f.FanucSysInfo != nil {
		axisCount = f.FanucSysInfo.Axes
	}

	// 构建读取坐标的命令 - 基于C#实现
	request := f.buildReadArray(
		f.buildReadSingle(0xA4, 0, 0, 0, 0, 0),
		f.buildReadSingle(0x89, -1, 0, 0, 0, 0),
		f.buildReadSingle(0x88, 1, 0, 0, 0, 0),
		f.buildReadSingle(0x88, 2, 0, 0, 0, 0),
		f.buildReadSingle(0xA3, 0, -1, 0, 0, 0),
		f.buildReadSingle(0x26, 0, -1, 0, 0, 0), // 绝对坐标
		f.buildReadSingle(0x26, 1, -1, 0, 0, 0), // 机械坐标
		f.buildReadSingle(0x26, 2, -1, 0, 0, 0), // 相对坐标
		f.buildReadSingle(0x26, 3, -1, 0, 0, 0),
		f.buildReadSingle(0xA4, 0, 0, 0, 0, 0),
	)

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SysAllCoors](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) < 8 {
		return common.NewFailedResultWithData[*SysAllCoors]("响应数据不足", -1)
	}

	allCoors := &SysAllCoors{}

	// 解析各种坐标 - 基于C#实现
	allCoors.MachineCoords = f.getFanucDoubleArray(contentArray[5], 14, axisCount)  // 绝对坐标
	allCoors.WorkCoords = f.getFanucDoubleArray(contentArray[6], 14, axisCount)     // 机械坐标
	allCoors.RelativeCoords = f.getFanucDoubleArray(contentArray[7], 14, axisCount) // 相对坐标

	return common.NewSuccessResultWithData(allCoors)
}

// ai写的逻辑，报警包长度不太对
/*// ReadSystemAlarm_读取系统报警信息
func (f *FanucSeries0i) ReadSystemAlarm() *common.OperateResultWithData[[]*SysAlarm] {
	// 构建读取报警的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x23, -1, 10, 2, 64, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]*SysAlarm](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]*SysAlarm]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]*SysAlarm](checkResult.Message, checkResult.ErrorCode)
	}

	var alarms []*SysAlarm

	// 解析报警数据
	if len(result) > 14 {
		alarmData := result[14:]
		// 每个报警记录大约32字节
		alarmCount := len(alarmData) / 32

		for i := 0; i < alarmCount; i++ {
			alarm := &SysAlarm{}
			err := alarm.LoadFromBytes(alarmData, i*32)
			if err == nil {
				alarms = append(alarms, alarm)
			}
		}
	}

	return common.NewSuccessResultWithData(alarms)
}
*/

// ReadSystemAlarm 读取系统报警信息（对齐 Java 逻辑）
func (f *FanucSeries0i) ReadSystemAlarm() *common.OperateResultWithData[[]*SysAlarm] {
	// 构建读取报警的命令 - 基于 Java/C# 实现
	request := f.buildReadArray(f.buildReadSingle(0x23, -1, 10, 2, 64, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]*SysAlarm](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]*SysAlarm]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 报警数据长度检查
	if len(result) < 14 {
		return common.NewFailedResultWithData[[]*SysAlarm]("报警数据长度不足", -1)
	}

	// 对齐 Java: getByteTransform().TransUInt16(result.get(0), 12)
	totalLen := int(f.ByteTransform.GetByteOrder().Uint16(result[12:14]))
	if totalLen <= 0 {
		return common.NewSuccessResultWithData([]*SysAlarm{})
	}

	// 每个报警记录80字节
	alarmCount := totalLen / 80
	alarms := make([]*SysAlarm, 0, alarmCount)

	for i := 0; i < alarmCount; i++ {
		base := 14 + i*80

		if len(result) < base+30 {
			break // 数据不足
		}

		alarm := &SysAlarm{}

		// AlarmId = Int32(result, 14 + 80 * i)
		alarm.AlarmID = int16(f.ByteTransform.GetByteOrder().Uint32(result[base:]))

		// Type = Int16(result, 20 + 80 * i)
		alarm.AlarmType = int16(f.ByteTransform.GetByteOrder().Uint16(result[base+6:]))

		// Axis = Int16(result, 24 + 80 * i)
		alarm.AlarmNumber = int16(f.ByteTransform.GetByteOrder().Uint16(result[base+10:]))

		// msgLength = UInt16(result, 28 + 80 * i)
		if len(result) < base+30 {
			continue
		}
		msgLen := int(f.ByteTransform.GetByteOrder().Uint16(result[base+14:]))

		// Message = new String(result, 30 + 80 * i, msgLength)
		start := base + 16
		end := start + msgLen
		if end > len(result) {
			end = len(result)
		}
		input := bytes.Trim(result[start:end], "\x00")

		msg, err := gbkToUnicode(input)
		if err != nil {
			alarm.AlarmMessage = string(input)
		} else {
			alarm.AlarmMessage = msg
		}

		alarms = append(alarms, alarm)
	}

	return common.NewSuccessResultWithData(alarms)
}

/*// ReadTimeData 读取时间数据
// timeType: 时间类型，-1为总运行时间，0为关机时间，1为操作时间，2为自动运行时间
func (f *FanucSeries0i) ReadTimeData(timeType int) *common.OperateResultWithData[int64] {
	// 构建读取时间数据的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x0120, int32(timeType), 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int64](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int64]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int64](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 16 {
		return common.NewFailedResultWithData[int64]("时间数据长度不足", -1)
	}

	// 解析时间数据（以秒为单位）
	timeValue := int64(f.ByteTransform.GetByteOrder().Uint32(result[8:12]))

	return common.NewSuccessResultWithData(timeValue)
}
*/

func (f *FanucSeries0i) ReadTimeData(timeType int) *common.OperateResultWithData[int64] {
	// 构建读取时间数据的命令
	request := f.buildReadArray(f.buildReadSingle(0x0120, int32(timeType), 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int64](read.Message, read.ErrorCode)
	}

	// 去掉前10字节
	if len(read.Content) <= 10 {
		return common.NewFailedResultWithData[int64]("响应内容长度不足", -1)
	}
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int64]("响应内容为空", -1)
	}

	result := contentArray[0]
	if len(result) < 22 { // 需要至少到偏移18+4
		return common.NewFailedResultWithData[int64]("时间数据长度不足", -1)
	}

	// 解析分钟和毫秒（4字节整数，小端）
	munite := int64(f.ByteTransform.GetByteOrder().Uint32(result[14:18]))
	millisecond := int64(f.ByteTransform.GetByteOrder().Uint32(result[18:22]))

	// 合法性检查
	if millisecond < 0 || millisecond > 60000 || munite < 0 {
		munite = int64(UtilitiesGetInt(result, 14))
		millisecond = int64(UtilitiesGetInt(result, 18))
	}

	seconds := millisecond / 1000
	totalSeconds := munite*60 + seconds

	return common.NewSuccessResultWithData(totalSeconds)
}

// UtilitiesGetInt Utilities.getInt 替代函数
func UtilitiesGetInt(data []byte, offset int) int {
	if len(data) < offset+4 {
		return 0
	}
	return int(int32(data[offset]) | int32(data[offset+1])<<8 | int32(data[offset+2])<<16 | int32(data[offset+3])<<24)
}

// ReadAlarmStatus 读取报警状态
func (f *FanucSeries0i) ReadAlarmStatus() *common.OperateResultWithData[int] {
	// 构建读取报警状态的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x1A, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[int](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[int](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) < 10 {
		return common.NewFailedResultWithData[int]("报警状态数据长度不足", -1)
	}

	// 解析报警状态
	alarmStatus := int(f.ByteTransform.GetByteOrder().Uint16(result[8:10]))

	return common.NewSuccessResultWithData(alarmStatus)
}

// ReadSysStatusInfo 读取系统状态信息
// 读取系统的基本信息状态，工作模式，运行状态，是否急停等等操作
// Read the basic information status of the system, working mode, running status, emergency stop, etc.
func (f *FanucSeries0i) ReadSysStatusInfo() *common.OperateResultWithData[*SysStatusInfo] {
	// 构建读取系统状态信息的命令 - 基于C#实现
	request := f.buildReadArray(
		f.buildReadSingle(0x19, 0, 0, 0, 0, 0),
		f.buildReadSingle(0xE1, 0, 0, 0, 0, 0),
		f.buildReadSingle(0x98, 0, 0, 0, 0, 0),
	)

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[*SysStatusInfo](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[*SysStatusInfo]("响应内容为空", -1)
	}

	// 创建状态信息对象
	statusInfo := &SysStatusInfo{}
	err := statusInfo.LoadFromBytes(contentArray)
	if err != nil {
		return common.NewFailedResultWithData[*SysStatusInfo]("解析状态信息失败: "+err.Error(), -1)
	}

	return common.NewSuccessResultWithData(statusInfo)
}

// ReadAxisNames 读取轴名称
func (f *FanucSeries0i) ReadAxisNames() *common.OperateResultWithData[[]string] {
	// 构建读取轴名称的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x89, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]string](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]string]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]string](checkResult.Message, checkResult.ErrorCode)
	}

	var axisNames []string

	// 解析轴名称（每个轴名2字节）
	if len(result) > 14 {
		axisData := result[14:]
		for i := 0; i < len(axisData); i += 2 {
			if i+1 < len(axisData) {
				axisName := string(axisData[i : i+2])
				axisName = strings.Trim(axisName, "\x00")
				if axisName != "" {
					axisNames = append(axisNames, axisName)
				}
			}
		}
	}

	return common.NewSuccessResultWithData(axisNames)
}

// ReadDiagnoss 读取诊断数据
// number: 诊断号
// length: 长度
// axis: 轴编号
func (f *FanucSeries0i) ReadDiagnoss(number, length, axis int) *common.OperateResultWithData[[]float64] {
	// 构建读取诊断数据的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x93, int32(number), int32(number+length-1), int32(axis), 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]float64](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]float64]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]float64](checkResult.Message, checkResult.ErrorCode)
	}

	// 解析诊断数据
	values := f.getFanucDoubleArray(result, 14, length)

	return common.NewSuccessResultWithData(values)
}

// ReadSpindleNames 读取主轴名称
func (f *FanucSeries0i) ReadSpindleNames() *common.OperateResultWithData[[]string] {
	// 构建读取主轴名称的命令 - 基于C#实现
	request := f.buildReadArray(f.buildReadSingle(0x8A, 0, 0, 0, 0, 0))

	read := f.ReadFromCoreServer(request)
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]string](read.Message, read.ErrorCode)
	}

	// 解析响应数据
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]string]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果的合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]string](checkResult.Message, checkResult.ErrorCode)
	}

	var spindleNames []string

	// 解析主轴名称（每个主轴名2字节）
	if len(result) > 14 {
		spindleData := result[14:]
		for i := 0; i < len(spindleData); i += 2 {
			if i+1 < len(spindleData) {
				spindleName := string(spindleData[i : i+2])
				spindleName = strings.Trim(spindleName, "\x00")
				if spindleName != "" {
					spindleNames = append(spindleNames, spindleName)
				}
			}
		}
	}

	return common.NewSuccessResultWithData(spindleNames)
}

/*// ReadProgramListInt 读取程序列表（整数形式）
func (f *FanucSeries0i) ReadProgramListInt() *common.OperateResultWithData[[]int] {
	// 构建读取程序列表的命令 - 基于C#实现
	read := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x06, 0x01, 0x13, 0, 0, 0)))
	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]int](read.Message, read.ErrorCode)
	}

	check := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x06, 0x1A0B, 0x13, 0, 0, 0)))
	if !check.IsSuccess {
		return common.NewFailedResultWithData[[]int](check.Message, check.ErrorCode)
	}

	// 解析程序列表
	var programs []int
	contentArray := f.extraContentArray(read.Content[10:])

	if len(contentArray) > 0 && len(contentArray[0]) > 14 {
		data := contentArray[0][14:]
		// 每个程序号4字节
		for i := 0; i < len(data); i += 4 {
			if i+4 <= len(data) {
				programNumber := int(f.ByteTransform.GetByteOrder().Uint32(data[i : i+4]))
				if programNumber > 0 {
					programs = append(programs, programNumber)
				}
			}
		}
	}

	return common.NewSuccessResultWithData(programs)
}*/

// ReadProgramListInt 读取程序列表（整数形式）
// Read program list (int form)
func (f *FanucSeries0i) ReadProgramListInt() *common.OperateResultWithData[[]int] {
	// 第一次读取
	read := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x06, 0x01, 0x13, 0, 0, 0)))
	// 第二次校验读取
	check := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x06, 0x1A0B, 0x13, 0, 0, 0)))

	if !read.IsSuccess {
		return common.NewFailedResultWithData[[]int](read.Message, read.ErrorCode)
	}
	if !check.IsSuccess {
		return common.NewFailedResultWithData[[]int](check.Message, check.ErrorCode)
	}

	// 去掉前10字节
	if len(read.Content) <= 10 {
		return common.NewFailedResultWithData[[]int]("响应内容长度不足", -1)
	}
	contentArray := f.extraContentArray(read.Content[10:])
	if len(contentArray) == 0 {
		return common.NewFailedResultWithData[[]int]("响应内容为空", -1)
	}

	result := contentArray[0]

	// 检查结果合法性
	checkResult := f.checkSingleResultLeagle(result)
	if !checkResult.IsSuccess {
		return common.NewFailedResultWithData[[]int](checkResult.Message, checkResult.ErrorCode)
	}

	if len(result) <= 14 {
		return common.NewFailedResultWithData[[]int]("结果数据长度不足", -1)
	}

	// 计算程序数量，每个块72字节，从偏移14开始
	dataLen := len(result) - 14
	count := dataLen / 72
	programs := make([]int, 0, count)

	for i := 0; i < count; i++ {
		offset := 14 + 72*i
		if offset+4 <= len(result) {
			number := int(f.ByteTransform.GetByteOrder().Uint32(result[offset : offset+4]))
			programs = append(programs, number)
		}
	}

	return common.NewSuccessResultWithData(programs)
}

// ReadCutterInfos 读取刀具信息
// cutterNumber: 刀具数量
func (f *FanucSeries0i) ReadCutterInfos(cutterNumber int) *common.OperateResultWithData[[]*CutterInfo] {
	if cutterNumber <= 0 {
		cutterNumber = 24 // 默认24把刀具
	}

	var cutters []*CutterInfo

	// 分别读取刀具的不同信息 - 基于C#实现
	read1 := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x08, 1, int32(cutterNumber), 0, 0, 0)))
	read2 := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x08, 1, int32(cutterNumber), 1, 0, 0)))
	read3 := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x08, 1, int32(cutterNumber), 2, 0, 0)))
	read4 := f.ReadFromCoreServer(f.buildReadArray(f.buildReadSingle(0x08, 1, int32(cutterNumber), 3, 0, 0)))

	result1 := f.extraContentArray(read1.Content[10:])
	result2 := f.extraContentArray(read2.Content[10:])
	result3 := f.extraContentArray(read3.Content[10:])
	result4 := f.extraContentArray(read4.Content[10:])

	check1 := len(result1) > 0 && f.checkSingleResultLeagle(result1[0]).IsSuccess
	check2 := len(result2) > 0 && f.checkSingleResultLeagle(result2[0]).IsSuccess
	check3 := len(result3) > 0 && f.checkSingleResultLeagle(result3[0]).IsSuccess
	check4 := len(result4) > 0 && f.checkSingleResultLeagle(result4[0]).IsSuccess

	// 组装刀具信息
	for i := 0; i < cutterNumber; i++ {
		cutter := &CutterInfo{
			ToolNumber: int16(i + 1),
		}

		// 读取各种补偿值
		if check1 && len(result1[0]) > 14+8*i+8 {
			cutter.ToolLength = f.getFanucDouble(result1[0], 14+8*i)
		}
		if check2 && len(result2[0]) > 14+8*i+8 {
			cutter.ToolWear = f.getFanucDouble(result2[0], 14+8*i)
		}
		if check3 && len(result3[0]) > 14+8*i+8 {
			cutter.ToolDiameter = f.getFanucDouble(result3[0], 14+8*i)
		}
		if check4 && len(result4[0]) > 14+8*i+8 {
			// 第四个读取可能是其他属性
		}

		cutters = append(cutters, cutter)
	}

	return common.NewSuccessResultWithData(cutters)
}

// ReadCutterNumber 读取当前刀具号
func (f *FanucSeries0i) ReadCutterNumber() *common.OperateResultWithData[int] {
	// 从系统宏变量读取当前刀具号 - 基于C#实现
	result := f.ReadSystemMacroValue(4120) // 一般T代码在宏变量4120
	if !result.IsSuccess {
		return common.NewFailedResultWithData[int](result.Message, result.ErrorCode)
	}

	return common.NewSuccessResultWithData(int(result.Content))
}

// ReadDeviceWorkPiecesSize 读取工件尺寸
// Read workpiece size
func (f *FanucSeries0i) ReadDeviceWorkPiecesSize() *common.OperateResultWithData[[]float64] {
	return f.ReadSystemMacroValueArray(601, 20)
}

// String 返回连接的字符串表示
func (f *FanucSeries0i) String() string {
	return fmt.Sprintf("FanucSeries0i[%s:%d]", f.IPAddress, f.Port)
}
