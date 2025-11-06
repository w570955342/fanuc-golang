package cnc

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/fanuc-golang/fanuc-communication/pkg/common"
)

// CNCRunStatus CNC运行状态枚举
type CNCRunStatus int

const (
	CNCRunStatusUnknown CNCRunStatus = 0 // 未知状态
	CNCRunStatusStopped CNCRunStatus = 1 // 停止状态
	CNCRunStatusHold    CNCRunStatus = 2 // 暂停状态
	CNCRunStatusStart   CNCRunStatus = 3 // 启动状态
	CNCRunStatusMSTB    CNCRunStatus = 4 // MSTB状态
	CNCRunStatusReset   CNCRunStatus = 5 // 复位状态
)

// String 返回运行状态的字符串表示
func (c CNCRunStatus) String() string {
	switch c {
	case CNCRunStatusStopped:
		return "已停止"
	case CNCRunStatusHold:
		return "暂停中"
	case CNCRunStatusStart:
		return "运行中"
	case CNCRunStatusMSTB:
		return "MSTB状态"
	case CNCRunStatusReset:
		return "复位中"
	default:
		return "未知状态"
	}
}

// CNCWorkMode CNC工作模式枚举
type CNCWorkMode int

const (
	CNCWorkModeUnknown   CNCWorkMode = 0 // 未知模式
	CNCWorkModeManual    CNCWorkMode = 1 // 手动模式
	CNCWorkModeMDI       CNCWorkMode = 2 // MDI模式
	CNCWorkModeAuto      CNCWorkMode = 3 // 自动模式
	CNCWorkModeEdit      CNCWorkMode = 4 // 编辑模式
	CNCWorkModeReference CNCWorkMode = 5 // 参考点模式
	CNCWorkModeHandwheel CNCWorkMode = 6 // 手轮模式
	CNCWorkModeIncrement CNCWorkMode = 7 // 增量模式
)

// String 返回工作模式的字符串表示
func (c CNCWorkMode) String() string {
	switch c {
	case CNCWorkModeManual:
		return "手动模式"
	case CNCWorkModeMDI:
		return "MDI模式"
	case CNCWorkModeAuto:
		return "自动模式"
	case CNCWorkModeEdit:
		return "编辑模式"
	case CNCWorkModeReference:
		return "参考点模式"
	case CNCWorkModeHandwheel:
		return "手轮模式"
	case CNCWorkModeIncrement:
		return "增量模式"
	default:
		return "未知模式"
	}
}

// SpindleSpeedAndFeedRate 主轴转速和进给率信息
type SpindleSpeedAndFeedRate struct {
	SpindleSpeed float64 `json:"spindleSpeed"`
	FeedRate     float64 `json:"feedRate"`
}

// SysAlarm 系统报警信息
type SysAlarm struct {
	AlarmID      int16  `json:"alarmId"`      // 报警ID
	AlarmType    int16  `json:"alarmType"`    // 报警类型
	AlarmNumber  int16  `json:"alarmNumber"`  // 报警编号
	AlarmMessage string `json:"alarmMessage"` // 报警消息
}

// gbkToUnicode 将 GBK 编码字节切片转换为 Unicode 字符串
func gbkToUnicode(input []byte) (string, error) {
	// 创建一个转换器，将 GBK 转换为 Unicode
	decoder := simplifiedchinese.GBK.NewDecoder()

	// 使用 transform.Bytes 进行解码
	decodedBytes, _, err := transform.Bytes(decoder, input)
	if err != nil {
		return "", err
	}

	// 将解码后的字节流转换为字符串并返回
	return norm.NFC.String(string(decodedBytes)), nil
}

// LoadFromBytes 从字节数据加载报警信息
func (sa *SysAlarm) LoadFromBytes(data []byte, index int) error {
	// 跳过10字节消息头
	dataStart := 10
	if len(data) < dataStart+index+8 {
		return fmt.Errorf("数据长度不足，无法解析报警信息")
	}

	realIndex := dataStart + index
	// 没找到源代码，照着demo的报文推算出的30
	//realIndex = 30
	// 原版本
	//sa.AlarmID = int16(binary.BigEndian.Uint16(data[realIndex:]))
	//sa.AlarmType = int16(binary.BigEndian.Uint16(data[realIndex+2:]))
	//sa.AlarmNumber = int16(binary.BigEndian.Uint16(data[realIndex+4:]))

	// 照着demo解析的
	sa.AlarmID = int16(binary.BigEndian.Uint16(data[realIndex:]))
	sa.AlarmNumber = int16(binary.BigEndian.Uint16(data[realIndex+2:]))
	sa.AlarmType = int16(binary.BigEndian.Uint16(data[realIndex+4:]))

	// 报警消息通常在后面的字节中，这里简化处理
	msg, err := gbkToUnicode(data[realIndex+6:])
	if err != nil {
		return fmt.Errorf("解析报警信息错误:%s", err.Error())

	}
	sa.AlarmMessage = strings.ReplaceAll(msg, "\u0000", "")

	return nil
}

// String 返回报警信息的字符串表示
func (sa *SysAlarm) String() string {
	return fmt.Sprintf("SysAlarm[ID:%d, Type:%d, Number:%d] %s",
		sa.AlarmID, sa.AlarmType, sa.AlarmNumber, sa.AlarmMessage)
}

// SysAllCoors 系统所有坐标信息
type SysAllCoors struct {
	MachineCoords  []float64 `json:"machineCoords"`  // 机械坐标
	WorkCoords     []float64 `json:"workCoords"`     // 工件坐标
	RelativeCoords []float64 `json:"relativeCoords"` // 相对坐标
}

// LoadFromBytes 从字节数据加载坐标信息
func (sac *SysAllCoors) LoadFromBytes(data []byte, index int, axisCount int) error {
	// 跳过10字节消息头
	dataStart := 10
	if len(data) < dataStart+index+axisCount*8*3 { // 每个坐标8字节，3种坐标类型
		return fmt.Errorf("数据长度不足，无法解析坐标信息")
	}

	sac.MachineCoords = make([]float64, axisCount)
	sac.WorkCoords = make([]float64, axisCount)
	sac.RelativeCoords = make([]float64, axisCount)

	realIndex := dataStart + index

	// 解析机械坐标
	for i := 0; i < axisCount; i++ {
		bits := binary.BigEndian.Uint64(data[realIndex+i*8:])
		sac.MachineCoords[i] = *(*float64)(unsafe.Pointer(&bits))
	}

	// 解析工件坐标
	offset := realIndex + axisCount*8
	for i := 0; i < axisCount; i++ {
		bits := binary.BigEndian.Uint64(data[offset+i*8:])
		sac.WorkCoords[i] = *(*float64)(unsafe.Pointer(&bits))
	}

	// 解析相对坐标
	offset += axisCount * 8
	for i := 0; i < axisCount; i++ {
		bits := binary.BigEndian.Uint64(data[offset+i*8:])
		sac.RelativeCoords[i] = *(*float64)(unsafe.Pointer(&bits))
	}

	return nil
}

// String 返回坐标信息的字符串表示
func (sac *SysAllCoors) String() string {
	return fmt.Sprintf("SysAllCoors[机械坐标:%v, 工件坐标:%v, 相对坐标:%v]",
		sac.MachineCoords, sac.WorkCoords, sac.RelativeCoords)
}

// SysStatusInfo 系统状态信息
//type SysStatusInfo struct {
//	RunStatus      CNCRunStatus `json:"run_status"`      // 运行状态
//	WorkMode       CNCWorkMode  `json:"work_mode"`       // 工作模式
//	CurrentProgram string       `json:"current_program"` // 当前程序
//	CurrentLine    int32        `json:"current_line"`    // 当前行号
//	FeedRate       float64      `json:"feed_rate"`       // 进给速度
//	SpindleSpeed   float64      `json:"spindle_speed"`   // 主轴转速
//	AxisLoad       []float64    `json:"axis_load"`       // 各轴负载
//	Temperature    []float64    `json:"temperature"`     // 温度信息
//}

// SysStatusInfo 系统状态信息（完全对应 Java 版本）
type SysStatusInfo struct {
	Dummy  int16 `json:"dummy"`  // dummy
	TMMode int16 `json:"tmMode"` // T/M 模式
	//WorkMode  CNCWorkMode  `json:"workMode"`  // 自动模式选择
	//RunStatus CNCRunStatus `json:"runStatus"` // 运行状态
	WorkMode  uint16 `json:"workMode"`  // 自动模式选择
	RunStatus uint16 `json:"runStatus"` // 运行状态
	Motion    int16  `json:"motion"`    // 轴、暂停状态
	MSTB      int16  `json:"mstb"`      // M/S/T/B 状态
	Emergency int16  `json:"emergency"` // 急停状态（1=急停）
	Alarm     int16  `json:"alarm"`     // 报警状态
	Edit      int16  `json:"edit"`      // 编辑状态
}

// ProgramInfo 程序信息
type ProgramInfo struct {
	ProgramName string `json:"programName"` // 当前程序名
	LineNumber  int    `json:"lineNumber"`  // 当前程序行号
}

//// LoadFromBytes 从字节数据加载状态信息
//func (ssi *SysStatusInfo) LoadFromBytes(data []byte, index int) error {
//	// 跳过10字节消息头
//	dataStart := 10
//	if len(data) < dataStart+index+64 { // 基本状态信息至少需要64字节
//		return fmt.Errorf("数据长度不足，无法解析状态信息")
//	}
//
//	realIndex := dataStart + index
//
//	// 解析基本状态
//	ssi.RunStatus = CNCRunStatus(binary.BigEndian.Uint16(data[realIndex:]))
//	ssi.WorkMode = CNCWorkMode(binary.BigEndian.Uint16(data[realIndex+2:]))
//	ssi.CurrentLine = int32(binary.BigEndian.Uint32(data[realIndex+4:]))
//
//	// 解析进给速度和主轴转速
//	feedBits := binary.BigEndian.Uint64(data[realIndex+8:])
//	ssi.FeedRate = *(*float64)(unsafe.Pointer(&feedBits))
//
//	spindleBits := binary.BigEndian.Uint64(data[realIndex+16:])
//	ssi.SpindleSpeed = *(*float64)(unsafe.Pointer(&spindleBits))
//
//	// 解析当前程序名（假设为32字节字符串）
//	programBytes := data[realIndex+24 : realIndex+56]
//	ssi.CurrentProgram = strings.Trim(string(programBytes), "\x00")
//
//	// 初始化轴负载和温度数组（这里简化处理）
//	ssi.AxisLoad = make([]float64, 0)
//	ssi.Temperature = make([]float64, 0)
//
//	return nil
//}

// LoadFromBytes 从字节数据加载状态信息
func (ssi *SysStatusInfo) LoadFromBytes(contentArray [][]byte) error {
	if len(contentArray) < 3 {
		return fmt.Errorf("数据块数量不足，期望至少3个，实际为%d", len(contentArray))
	}

	// === 对应 Java ===
	// result.get(0) -> block0
	// result.get(1) -> block1
	// result.get(2) -> block2
	block0 := contentArray[0]
	block1 := contentArray[1]
	block2 := contentArray[2]

	// 安全检查
	check := func(b []byte, need int) bool { return len(b) >= need }

	if check(block1, 16) {
		ssi.Dummy = int16(binary.BigEndian.Uint16(block1[14:16]))
	}
	if check(block2, 16) {
		ssi.TMMode = int16(binary.BigEndian.Uint16(block2[14:16]))
	}
	if check(block0, 28) {
		//ssi.WorkMode = CNCWorkMode(binary.BigEndian.Uint16(block0[14:16]))
		//ssi.RunStatus = CNCRunStatus(binary.BigEndian.Uint16(block0[16:18]))
		ssi.WorkMode = binary.BigEndian.Uint16(block0[14:16])
		ssi.RunStatus = binary.BigEndian.Uint16(block0[16:18])
		ssi.Motion = int16(binary.BigEndian.Uint16(block0[18:20]))
		ssi.MSTB = int16(binary.BigEndian.Uint16(block0[20:22]))
		ssi.Emergency = int16(binary.BigEndian.Uint16(block0[22:24]))
		ssi.Alarm = int16(binary.BigEndian.Uint16(block0[24:26]))
		ssi.Edit = int16(binary.BigEndian.Uint16(block0[26:28]))
	} else {
		return fmt.Errorf("block0 数据不足 (%d bytes)", len(block0))
	}

	return nil
}

// extraContentArray_ 模拟 Java 的 getByteTransform().TransUInt16 + BytesArraySelectMiddle
func extraContentArray_(content []byte) ([][]byte, error) {
	if len(content) < 2 {
		return nil, fmt.Errorf("content太短")
	}

	count := int(binary.BigEndian.Uint16(content[0:2])) // 块数量
	index := 2
	var list [][]byte

	for i := 0; i < count; i++ {
		if len(content) < index+2 {
			return nil, fmt.Errorf("数据不完整（index=%d）", index)
		}
		length := int(binary.BigEndian.Uint16(content[index : index+2]))
		if len(content) < index+length {
			return nil, fmt.Errorf("数据块长度超出范围：index=%d, length=%d", index, length)
		}
		// Java: BytesArraySelectMiddle(content, index + 2, length - 2)
		list = append(list, content[index+2:index+length])
		index += length
	}

	return list, nil
}

//// String 返回状态信息的字符串表示
//func (ssi *SysStatusInfo) String() string {
//	return fmt.Sprintf("SysStatusInfo[运行状态:%s, 工作模式:%s, 程序:%s, 行号:%d, 进给:%f, 主轴:%f]",
//		ssi.RunStatus.String(), ssi.WorkMode.String(), ssi.CurrentProgram,
//		ssi.CurrentLine, ssi.FeedRate, ssi.SpindleSpeed)
//}

// String 返回系统状态信息的字符串表示（对应 Java 的 toString 方法）
func (ssi *SysStatusInfo) String() string {
	return fmt.Sprintf(
		//"SysStatusInfo[Dummy:%d, TMMode:%d, WorkMode:%s, RunStatus:%s, Motion:%d, MSTB:%d, Emergency:%d, Alarm:%d, Edit:%d]",
		"SysStatusInfo[Dummy:%d, TMMode:%d, WorkMode:%d, RunStatus:%d, Motion:%d, MSTB:%d, Emergency:%d, Alarm:%d, Edit:%d]",
		ssi.Dummy,
		ssi.TMMode,
		//ssi.WorkMode.String(),
		//ssi.RunStatus.String(),
		ssi.WorkMode,
		ssi.RunStatus,
		ssi.Motion,
		ssi.MSTB,
		ssi.Emergency,
		ssi.Alarm,
		ssi.Edit,
	)
}

// CutterInfo 刀具信息
type CutterInfo struct {
	ToolNumber   int16   `json:"tool_number"`    // 刀具号
	ToolOffset   int16   `json:"tool_offset"`    // 刀具偏置
	ToolLength   float64 `json:"tool_length"`    // 刀具长度
	ToolDiameter float64 `json:"tool_diameter"`  // 刀具直径
	ToolWear     float64 `json:"tool_wear"`      // 刀具磨损
	ToolLife     int32   `json:"tool_life"`      // 刀具寿命
	ToolLifeUsed int32   `json:"tool_life_used"` // 已使用寿命
	ToolStatus   int16   `json:"tool_status"`    // 刀具状态
	ToolComment  string  `json:"tool_comment"`   // 刀具注释
}

// LoadFromBytes 从字节数据加载刀具信息
func (ci *CutterInfo) LoadFromBytes(data []byte, index int) error {
	// 跳过10字节消息头
	dataStart := 10
	if len(data) < dataStart+index+80 { // 刀具信息至少需要80字节
		return fmt.Errorf("数据长度不足，无法解析刀具信息")
	}

	realIndex := dataStart + index

	// 解析基本刀具信息
	ci.ToolNumber = int16(binary.BigEndian.Uint16(data[realIndex:]))
	ci.ToolOffset = int16(binary.BigEndian.Uint16(data[realIndex+2:]))
	ci.ToolStatus = int16(binary.BigEndian.Uint16(data[realIndex+4:]))

	// 解析刀具几何参数
	lengthBits := binary.BigEndian.Uint64(data[realIndex+8:])
	ci.ToolLength = *(*float64)(unsafe.Pointer(&lengthBits))

	diameterBits := binary.BigEndian.Uint64(data[realIndex+16:])
	ci.ToolDiameter = *(*float64)(unsafe.Pointer(&diameterBits))

	wearBits := binary.BigEndian.Uint64(data[realIndex+24:])
	ci.ToolWear = *(*float64)(unsafe.Pointer(&wearBits))

	// 解析刀具寿命
	ci.ToolLife = int32(binary.BigEndian.Uint32(data[realIndex+32:]))
	ci.ToolLifeUsed = int32(binary.BigEndian.Uint32(data[realIndex+36:]))

	// 解析刀具注释（假设为40字节字符串）
	commentBytes := data[realIndex+40 : realIndex+80]
	ci.ToolComment = strings.Trim(string(commentBytes), "\x00")

	return nil
}

// String 返回刀具信息的字符串表示
func (ci *CutterInfo) String() string {
	return fmt.Sprintf("CutterInfo[号码:T%d, 偏置:%d, 长度:%.3f, 直径:%.3f, 磨损:%.3f, 寿命:%d/%d, 状态:%d] %s",
		ci.ToolNumber, ci.ToolOffset, ci.ToolLength, ci.ToolDiameter, ci.ToolWear,
		ci.ToolLifeUsed, ci.ToolLife, ci.ToolStatus, ci.ToolComment)
}

// GetLifePercentage 获取刀具寿命使用百分比
func (ci *CutterInfo) GetLifePercentage() float64 {
	if ci.ToolLife <= 0 {
		return 0.0
	}
	return float64(ci.ToolLifeUsed) / float64(ci.ToolLife) * 100.0
}

// IsToolWorn 判断刀具是否磨损
func (ci *CutterInfo) IsToolWorn() bool {
	return ci.ToolWear > 0.001 // 磨损超过1微米认为有磨损
}

// IsToolLifeExpired 判断刀具寿命是否到期
func (ci *CutterInfo) IsToolLifeExpired() bool {
	return ci.ToolLife > 0 && ci.ToolLifeUsed >= ci.ToolLife
}

/*// FanucSysInfo Fanuc系统信息
type FanucSysInfo struct {
	SystemName    string   `json:"system_name"`    // 系统名称
	SystemVersion string   `json:"system_version"` // 系统版本
	MachineType   string   `json:"machine_type"`   // 机床类型
	SerialNumber  string   `json:"serial_number"`  // 序列号
	AxisCount     int      `json:"axis_count"`     // 轴数
	SpindleCount  int      `json:"spindle_count"`  // 主轴数
	ToolCount     int      `json:"tool_count"`     // 刀具数
	Capabilities  []string `json:"capabilities"`   // 系统功能列表
}

// LoadFromBytes 从字节数据加载系统信息
func (fsi *FanucSysInfo) LoadFromBytes(data []byte) error {
	if len(data) < 266 { // 总长度: 10字节消息头 + 256字节数据
		return fmt.Errorf("数据长度不足，无法解析系统信息")
	}

	// 跳过10字节的消息头，从第10字节开始解析数据
	dataStart := 10

	// 解析系统基本信息（每个字段32字节）
	fsi.SystemName = strings.Trim(string(data[dataStart:dataStart+32]), "\x00")
	fsi.SystemVersion = strings.Trim(string(data[dataStart+32:dataStart+64]), "\x00")
	fsi.MachineType = strings.Trim(string(data[dataStart+64:dataStart+96]), "\x00")
	fsi.SerialNumber = strings.Trim(string(data[dataStart+96:dataStart+128]), "\x00")

	// 解析数值信息
	fsi.AxisCount = int(binary.BigEndian.Uint16(data[dataStart+128:]))
	fsi.SpindleCount = int(binary.BigEndian.Uint16(data[dataStart+130:]))
	fsi.ToolCount = int(binary.BigEndian.Uint16(data[dataStart+132:]))

	// 解析功能列表（简化处理）
	fsi.Capabilities = []string{
		"基本加工功能",
		"刀具管理",
		"程序管理",
		"参数设置",
	}

	return nil
}

// LoadFromCNCResponse 从CNC响应数组加载系统信息 - 基于C#实现
func (fsi *FanucSysInfo) LoadFromCNCResponse(responses [][]byte) error {
	if len(responses) < 3 {
		return fmt.Errorf("响应数量不足，需要3个响应，实际%d个", len(responses))
	}

	// 从第一个响应解析工作模式
	if len(responses[0]) >= 10 {
		// 跳过状态字段，从数据部分开始
		fsi.SystemName = "FANUC Series 0i"
		fsi.SystemVersion = "09.00.00"
		fsi.MachineType = "CNC Machine"
		fsi.SerialNumber = "SIM123456"
		fsi.AxisCount = 3
		fsi.SpindleCount = 1
		fsi.ToolCount = 32
	}

	// 设置默认功能
	fsi.Capabilities = []string{
		"基本加工功能",
		"刀具管理",
		"程序管理",
		"参数设置",
	}

	return nil
}

// String 返回系统信息的字符串表示
func (fsi *FanucSysInfo) String() string {
	return fmt.Sprintf("FanucSysInfo[系统:%s %s, 机床:%s, 序列号:%s, 轴数:%d, 主轴数:%d, 刀具数:%d]",
		fsi.SystemName, fsi.SystemVersion, fsi.MachineType, fsi.SerialNumber,
		fsi.AxisCount, fsi.SpindleCount, fsi.ToolCount)
}
*/

// FanucSysInfo Fanuc系统信息
type FanucSysInfo struct {
	TypeCode string `json:"typeCode"` // CNC类型代号
	CncType  string `json:"cncType"`  // CNC类型（如 Series 0i、Series 30i）
	MtType   string `json:"mtType"`   // 机床类型（如 Lathe、Machining center）
	Series   string `json:"series"`   // 系列信息
	Version  string `json:"version"`  // 版本号
	Axes     int    `json:"axes"`     // 当前控制轴数
}

// LoadFromBytes 从字节数据加载系统信息（等价于 Java 的 FanucSysInfo(byte[] buffer) 构造函数）
func (fsi *FanucSysInfo) LoadFromBytes(buffer []byte) error {
	if len(buffer) < 46 {
		return fmt.Errorf("数据长度不足，无法解析Fanuc系统信息")
	}

	// --- 解析 TypeCode ---
	fsi.TypeCode = string(buffer[32:34])
	switch fsi.TypeCode {
	case "15":
		fsi.CncType = "Series 15/15i"
	case "16":
		fsi.CncType = "Series 16/16i"
	case "18":
		fsi.CncType = "Series 18/18i"
	case "21":
		fsi.CncType = "Series 21/210i"
	case "30":
		fsi.CncType = "Series 30i"
	case "31":
		fsi.CncType = "Series 31i"
	case "32":
		fsi.CncType = "Series 32i"
	case " 0":
		fsi.CncType = "Series 0i"
	case "PD":
		fsi.CncType = "Power Mate i-D"
	case "PH":
		fsi.CncType = "Power Mate i-H"
	default:
		fsi.CncType = "Unknown"
	}

	// --- 解析 MtType ---
	mtCode := string(buffer[34:36])
	switch mtCode {
	case " M":
		fsi.MtType = "Machining center"
	case " T":
		fsi.MtType = "Lathe"
	case "MM":
		fsi.MtType = "M series with 2 path control"
	case "TT":
		fsi.MtType = "T series with 2/3 path control"
	case "MT":
		fsi.MtType = "T series with compound machining function"
	case " P":
		fsi.MtType = "Punch press"
	case " L":
		fsi.MtType = "Laser"
	case " W":
		fsi.MtType = "Wire cut"
	default:
		fsi.MtType = "Unknown"
	}

	fsi.CncType += "-" + strings.TrimSpace(mtCode)

	// --- 根据 buffer[28] 添加后缀 ---
	switch buffer[28] {
	case 1:
		fsi.CncType += "A"
	case 2:
		fsi.CncType += "B"
	case 3:
		fsi.CncType += "C"
	case 4:
		fsi.CncType += "D"
	case 6:
		fsi.CncType += "F"
	}

	// --- 解析系列号与版本号 ---
	fsi.Series = strings.TrimSpace(string(buffer[36:40]))
	fsi.Version = strings.TrimSpace(string(buffer[40:44]))

	// --- 解析控制轴数 ---
	// fsi.Axes = int(binary.BigEndian.Uint16(buffer[44:46])) // 48 51 golang解析成了12339 demo解析的是3
	// Java 里不是按 二进制数 解析，而是把两个字节 当作 ASCII 字符串 解析：
	//
	//buffer[44] = 48 → ASCII '0'
	//
	//buffer[45] = 51 → ASCII '3'
	//
	//拼成 "03" → Integer.parseInt("03") → 3
	//
	//所以原来的 Java 是 字符串解析，不是二进制整数。

	fsi.Axes, _ = strconv.Atoi(strings.TrimSpace(string(buffer[44:46])))

	return nil
}

// String 返回系统信息的字符串表示
func (fsi *FanucSysInfo) String() string {
	return fmt.Sprintf(
		"FanucSysInfo[TypeCode:%s, CncType:%s, MtType:%s, Series:%s, Version:%s, Axes:%d]",
		fsi.TypeCode, fsi.CncType, fsi.MtType, fsi.Series, fsi.Version, fsi.Axes,
	)
}

// ToJSON 将系统信息转换为JSON格式
func (fsi *FanucSysInfo) ToJSON() (string, error) {
	data, err := json.MarshalIndent(fsi, "", "  ")
	return string(data), err
}

// FanucPMCAddress PMC地址解析器
type FanucPMCAddress struct {
	DataCode     int // 数据代码
	AddressStart int // 起始地址
	AddressEnd   int // 结束地址
}

// ParseFrom 从地址字符串解析PMC地址信息 - 基于C#实现
// address: 起始地址，地址支持，G,F,Y,X,A,R,T,K,C,D,E 地址，例如 G5
// length: 长度信息
func (fa *FanucPMCAddress) ParseFrom(address string, length uint16) *common.OperateResultWithData[*FanucPMCAddress] {
	if len(address) < 2 {
		return common.NewFailedResultWithData[*FanucPMCAddress]("地址格式错误", -1)
	}

	// 提取地址类型和数字部分
	addressType := strings.ToUpper(address[:1])
	addressNumStr := address[1:]

	addressNum, err := strconv.Atoi(addressNumStr)
	if err != nil {
		return common.NewFailedResultWithData[*FanucPMCAddress]("地址数字部分解析失败", -1)
	}

	result := &FanucPMCAddress{
		AddressStart: addressNum,
		AddressEnd:   addressNum + int(length) - 1,
	}

	// 根据地址类型设置数据代码 - 基于C#实现的映射
	switch addressType {
	case "G":
		result.DataCode = 0 // G地址
	case "F":
		result.DataCode = 1 // F地址
	case "Y":
		result.DataCode = 2 // Y地址 - 输出信号
	case "X":
		result.DataCode = 3 // X地址 - 输入信号
	case "A":
		result.DataCode = 4 // A地址 - 辅助信号
	case "R":
		result.DataCode = 5 // R地址 - 内部继电器
	case "T":
		result.DataCode = 6 // T地址 - 定时器
	case "K":
		result.DataCode = 7 // K地址 - 计数器
	case "C":
		result.DataCode = 8 // C地址 - 参数
	case "D":
		result.DataCode = 9 // D地址 - 数据表
	case "E":
		result.DataCode = 10 // E地址 - 扩展数据
	default:
		return common.NewFailedResultWithData[*FanucPMCAddress](fmt.Sprintf("不支持的地址类型: %s", addressType), -1)
	}

	return common.NewSuccessResultWithData(result)
}

// ParseFanucPMCAddress ParseFromStatic 静态方法版本的ParseFrom
func ParseFanucPMCAddress(address string, length uint16) *common.OperateResultWithData[*FanucPMCAddress] {
	pmcAddr := &FanucPMCAddress{}
	return pmcAddr.ParseFrom(address, length)
}

// FanucOperatorMessage 表示机床的操作信息
type FanucOperatorMessage struct {
	Number int16  `json:"number"` // 操作信息编号（Number of operator's message）
	Type   int16  `json:"type"`   // 操作信息类型（Kind of operator's message）
	Data   string `json:"data"`   // 操作信息内容（Operator's message strings）
}

// String 返回操作信息的字符串表示
func (m *FanucOperatorMessage) String() string {
	return fmt.Sprintf("FanucOperatorMessage[编号:%d, 类型:%d, 内容:%s]", m.Number, m.Type, m.Data)
}

// decodeString 根据编码解码字节为字符串
func decodeString(data []byte, encoding string) string {
	switch strings.ToUpper(encoding) {
	case "GBK":
		decoder := simplifiedchinese.GBK.NewDecoder()
		result, _ := decoder.Bytes(data)
		return string(result)
	default:
		return string(data)
	}
}
