package common

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

// INetMessage 网络消息接口
// 定义了网络消息解析的标准接口，用于解析不同协议的消息头和内容长度
type INetMessage interface {
	// GetProtocolHeadBytesLength 获取协议头长度
	GetProtocolHeadBytesLength() int

	// GetContentLengthByHeadBytes 根据消息头获取内容长度
	GetContentLengthByHeadBytes(headBytes []byte) int

	// SetHeadBytes 设置消息头字节
	SetHeadBytes(headBytes []byte)

	// GetHeadBytes 获取消息头字节
	GetHeadBytes() []byte
}

// NetMessageBase 网络消息基类
// 实现了INetMessage接口的基本功能
type NetMessageBase struct {
	headBytes []byte // 消息头字节数组
}

// SetHeadBytes 设置消息头字节
func (n *NetMessageBase) SetHeadBytes(headBytes []byte) {
	n.headBytes = make([]byte, len(headBytes))
	copy(n.headBytes, headBytes)
}

// GetHeadBytes 获取消息头字节
func (n *NetMessageBase) GetHeadBytes() []byte {
	return n.headBytes
}

// GetProtocolHeadBytesLength 获取协议头长度（默认实现）
func (n *NetMessageBase) GetProtocolHeadBytesLength() int {
	return 0 // 子类必须重写此方法
}

// GetContentLengthByHeadBytes 根据消息头获取内容长度（默认实现）
func (n *NetMessageBase) GetContentLengthByHeadBytes(headBytes []byte) int {
	return 0 // 子类必须重写此方法
}

// NetworkDoubleBase 双网络基类
// 提供TCP连接管理、数据收发等基础功能，支持同步和异步操作
type NetworkDoubleBase struct {
	IPAddress      string         // IP地址
	Port           int            // 端口号
	ConnectTimeOut time.Duration  // 连接超时时间
	ReceiveTimeOut time.Duration  // 接收超时时间
	ByteTransform  IByteTransform // 字节转换器
	conn           net.Conn       // 网络连接
	isConnected    bool           // 连接状态
}

// NewNetworkDoubleBase 创建网络基类实例
func NewNetworkDoubleBase(ipAddress string, port int) *NetworkDoubleBase {
	return &NetworkDoubleBase{
		IPAddress:      ipAddress,
		Port:           port,
		ConnectTimeOut: 10 * time.Second,
		ReceiveTimeOut: 10 * time.Second,
		ByteTransform:  NewRegularByteTransform(),
	}
}

// ConnectServer 连接到服务器
func (n *NetworkDoubleBase) ConnectServer() *OperateResult {
	if n.isConnected {
		return NewSuccessResult()
	}

	// 创建连接上下文，设置超时
	ctx, cancel := context.WithTimeout(context.Background(), n.ConnectTimeOut)
	defer cancel()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", n.IPAddress, n.Port))
	if err != nil {
		return NewFailedResult(fmt.Sprintf("连接服务器失败: %v", err), -1)
	}

	n.conn = conn
	n.isConnected = true

	// 执行初始化连接操作
	if result := n.InitializationOnConnect(); !result.IsSuccess {
		n.conn.Close()
		n.isConnected = false
		return result
	}

	return NewSuccessResult()
}

// InitializationOnConnect 连接成功后的初始化操作（子类可重写）
func (n *NetworkDoubleBase) InitializationOnConnect() *OperateResult {
	// 默认实现为空，子类根据需要重写
	return NewSuccessResult()
}

// DisconnectServer 断开服务器连接
func (n *NetworkDoubleBase) DisconnectServer() *OperateResult {
	if !n.isConnected || n.conn == nil {
		return NewSuccessResult()
	}

	// 执行断开前的额外操作
	n.ExtraOnDisconnect()

	err := n.conn.Close()
	n.conn = nil
	n.isConnected = false

	if err != nil {
		return NewFailedResult(fmt.Sprintf("断开连接失败: %v", err), -1)
	}

	return NewSuccessResult()
}

// ExtraOnDisconnect 断开连接前的额外操作（子类可重写）
func (n *NetworkDoubleBase) ExtraOnDisconnect() *OperateResult {
	// 默认实现为空，子类根据需要重写
	return NewSuccessResult()
}

// IsConnected 检查是否已连接
func (n *NetworkDoubleBase) IsConnected() bool {
	return n.isConnected && n.conn != nil
}

// ReadFromCoreServer 从核心服务器读取数据
func (n *NetworkDoubleBase) ReadFromCoreServer(send []byte) *OperateResultWithData[[]byte] {
	if !n.IsConnected() {
		return NewFailedResultWithData[[]byte]("未连接到服务器", -1)
	}

	// 发送数据
	_, err := n.conn.Write(send)
	if err != nil {
		return NewFailedResultWithData[[]byte](fmt.Sprintf("发送数据失败: %v", err), -1)
	}

	// 接收数据
	return n.ReceiveByMessage(n.GetNewNetMessage())
}

// ReadFromCoreServerWithMessage 使用指定消息格式从服务器读取数据
func (n *NetworkDoubleBase) ReadFromCoreServerWithMessage(send []byte, netMsg INetMessage) *OperateResultWithData[[]byte] {
	if !n.IsConnected() {
		return NewFailedResultWithData[[]byte]("未连接到服务器", -1)
	}

	// 发送数据
	_, err := n.conn.Write(send)
	if err != nil {
		return NewFailedResultWithData[[]byte](fmt.Sprintf("发送数据失败: %v", err), -1)
	}

	// 接收数据
	return n.ReceiveByMessage(netMsg)
}

// ReceiveByMessage 根据消息格式接收数据
func (n *NetworkDoubleBase) ReceiveByMessage(netMsg INetMessage) *OperateResultWithData[[]byte] {
	// 设置接收超时
	if err := n.conn.SetReadDeadline(time.Now().Add(n.ReceiveTimeOut)); err != nil {
		return NewFailedResultWithData[[]byte](fmt.Sprintf("设置接收超时失败: %v", err), -1)
	}

	// 接收消息头
	headBytes := make([]byte, netMsg.GetProtocolHeadBytesLength())
	_, err := io.ReadFull(n.conn, headBytes)
	if err != nil {
		return NewFailedResultWithData[[]byte](fmt.Sprintf("接收消息头失败: %v", err), -1)
	}

	netMsg.SetHeadBytes(headBytes)

	// 获取内容长度
	contentLength := netMsg.GetContentLengthByHeadBytes(headBytes)
	if contentLength <= 0 {
		// 没有内容数据，直接返回消息头
		return NewSuccessResultWithData(headBytes)
	}

	// 接收内容数据
	contentBytes := make([]byte, contentLength)
	_, err = io.ReadFull(n.conn, contentBytes)
	if err != nil {
		return NewFailedResultWithData[[]byte](fmt.Sprintf("接收消息内容失败: %v", err), -1)
	}

	// 合并消息头和内容
	result := make([]byte, len(headBytes)+len(contentBytes))
	copy(result, headBytes)
	copy(result[len(headBytes):], contentBytes)

	return NewSuccessResultWithData(result)
}

// GetNewNetMessage 获取新的网络消息实例（子类必须重写）
func (n *NetworkDoubleBase) GetNewNetMessage() INetMessage {
	// 这是一个虚拟方法，子类必须实现，返回一个实现了完整INetMessage接口的实例
	// 注意：实际使用中，子类应该重写此方法返回具体的消息类型
	msg := &NetMessageBase{}
	return msg
}

// WriteToServer 向服务器写入数据
func (n *NetworkDoubleBase) WriteToServer(data []byte) *OperateResult {
	if !n.IsConnected() {
		return NewFailedResult("未连接到服务器", -1)
	}

	_, err := n.conn.Write(data)
	if err != nil {
		return NewFailedResult(fmt.Sprintf("写入数据失败: %v", err), -1)
	}

	return NewSuccessResult()
}

// SetReceiveTimeOut 设置接收超时时间
func (n *NetworkDoubleBase) SetReceiveTimeOut(timeout time.Duration) {
	n.ReceiveTimeOut = timeout
}

// SetConnectTimeOut 设置连接超时时间
func (n *NetworkDoubleBase) SetConnectTimeOut(timeout time.Duration) {
	n.ConnectTimeOut = timeout
}

// GetRemoteAddress 获取远程地址
func (n *NetworkDoubleBase) GetRemoteAddress() string {
	return fmt.Sprintf("%s:%d", n.IPAddress, n.Port)
}

// String 返回网络连接的字符串表示
func (n *NetworkDoubleBase) String() string {
	return fmt.Sprintf("NetworkDouble[%s:%d]", n.IPAddress, n.Port)
}
