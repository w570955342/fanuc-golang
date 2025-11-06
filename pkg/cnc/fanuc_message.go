package cnc

import (
	"encoding/binary"

	"github.com/fanuc-golang/fanuc-communication/pkg/common"
)

// FanucSeriesMessage Fanuc数控机床的消息对象
// 实现了Fanuc CNC系列通信协议的消息格式解析
type FanucSeriesMessage struct {
	common.NetMessageBase
}

// NewCNCFanucSeriesMessage 创建新的Fanuc CNC系列消息实例
func NewCNCFanucSeriesMessage() *FanucSeriesMessage {
	return &FanucSeriesMessage{}
}

// GetProtocolHeadBytesLength 获取协议头字节长度
// Fanuc CNC协议的消息头固定为10字节
func (c *FanucSeriesMessage) GetProtocolHeadBytesLength() int {
	return 10
}

// GetContentLengthByHeadBytes 根据消息头字节获取内容长度
// 从消息头的第8、9字节读取内容长度，采用大端序
func (c *FanucSeriesMessage) GetContentLengthByHeadBytes(headBytes []byte) int {
	if len(headBytes) < 10 {
		return 0
	}
	// 使用正确的大端序解析
	return int(binary.BigEndian.Uint16(headBytes[8:10]))
}

// String 返回消息的字符串表示
func (c *FanucSeriesMessage) String() string {
	return "FanucSeriesMessage"
}
