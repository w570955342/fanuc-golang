package common

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

// OperateResult 表示操作结果的通用结构
// 用于封装所有操作的返回结果，包含成功状态、错误信息和数据内容
type OperateResult struct {
	IsSuccess bool   // 操作是否成功
	Message   string // 错误或状态信息
	ErrorCode int    // 错误代码
}

// NewSuccessResult 创建一个成功的操作结果
func NewSuccessResult() *OperateResult {
	return &OperateResult{
		IsSuccess: true,
		Message:   "",
		ErrorCode: 0,
	}
}

// NewFailedResult 创建一个失败的操作结果
func NewFailedResult(message string, errorCode int) *OperateResult {
	return &OperateResult{
		IsSuccess: false,
		Message:   message,
		ErrorCode: errorCode,
	}
}

// OperateResultWithData 带数据的操作结果
type OperateResultWithData[T any] struct {
	OperateResult
	Content T // 返回的数据内容
}

// NewSuccessResultWithData 创建一个带数据的成功结果
func NewSuccessResultWithData[T any](data T) *OperateResultWithData[T] {
	return &OperateResultWithData[T]{
		OperateResult: *NewSuccessResult(),
		Content:       data,
	}
}

// NewFailedResultWithData 创建一个带数据的失败结果
func NewFailedResultWithData[T any](message string, errorCode int) *OperateResultWithData[T] {
	return &OperateResultWithData[T]{
		OperateResult: *NewFailedResult(message, errorCode),
	}
}

// IByteTransform 字节转换接口
// 用于处理不同字节序和数据类型转换
type IByteTransform interface {
	// TransInt16 将字节数组转换为int16数组
	TransInt16(data []byte, index int, length int) []int16

	// TransInt32 将字节数组转换为int32数组
	TransInt32(data []byte, index int, length int) []int32

	// TransSingle 将字节数组转换为float32数组
	TransSingle(data []byte, index int, length int) []float32

	// TransBytes 将各种数据类型转换为字节数组
	TransBytes(values interface{}) []byte

	// GetByteOrder 获取字节序
	GetByteOrder() binary.ByteOrder
}

// RegularByteTransform 标准字节转换实现（小端序）
type RegularByteTransform struct{}

// NewRegularByteTransform 创建标准字节转换器
func NewRegularByteTransform() *RegularByteTransform {
	return &RegularByteTransform{}
}

// GetByteOrder 获取字节序（小端序）
func (r *RegularByteTransform) GetByteOrder() binary.ByteOrder {
	return binary.LittleEndian
}

// TransInt16 将字节数组转换为int16数组
func (r *RegularByteTransform) TransInt16(data []byte, index int, length int) []int16 {
	if len(data) < index+length*2 {
		return nil
	}

	result := make([]int16, length)
	for i := 0; i < length; i++ {
		result[i] = int16(binary.LittleEndian.Uint16(data[index+i*2:]))
	}
	return result
}

// TransInt32 将字节数组转换为int32数组
func (r *RegularByteTransform) TransInt32(data []byte, index int, length int) []int32 {
	if len(data) < index+length*4 {
		return nil
	}

	result := make([]int32, length)
	for i := 0; i < length; i++ {
		result[i] = int32(binary.LittleEndian.Uint32(data[index+i*4:]))
	}
	return result
}

// TransSingle 将字节数组转换为float32数组
func (r *RegularByteTransform) TransSingle(data []byte, index int, length int) []float32 {
	if len(data) < index+length*4 {
		return nil
	}

	result := make([]float32, length)
	for i := 0; i < length; i++ {
		bits := binary.LittleEndian.Uint32(data[index+i*4:])
		result[i] = *(*float32)(unsafe.Pointer(&bits))
	}
	return result
}

// TransBytes 将数据转换为字节数组
func (r *RegularByteTransform) TransBytes(values interface{}) []byte {
	switch v := values.(type) {
	case []int16:
		result := make([]byte, len(v)*2)
		for i, val := range v {
			binary.LittleEndian.PutUint16(result[i*2:], uint16(val))
		}
		return result
	case []int32:
		result := make([]byte, len(v)*4)
		for i, val := range v {
			binary.LittleEndian.PutUint32(result[i*4:], uint32(val))
		}
		return result
	case []float32:
		result := make([]byte, len(v)*4)
		for i, val := range v {
			bits := *(*uint32)(unsafe.Pointer(&val))
			binary.LittleEndian.PutUint32(result[i*4:], bits)
		}
		return result
	case []bool:
		// 按位打包布尔数组
		result := make([]byte, (len(v)+7)/8)
		for i, val := range v {
			if val {
				result[i/8] |= 1 << (i % 8)
			}
		}
		return result
	default:
		return nil
	}
}

// ReverseBytesTransform 反向字节转换实现（大端序）
type ReverseBytesTransform struct{}

// NewReverseBytesTransform 创建反向字节转换器
func NewReverseBytesTransform() *ReverseBytesTransform {
	return &ReverseBytesTransform{}
}

// GetByteOrder 获取字节序（大端序）
func (r *ReverseBytesTransform) GetByteOrder() binary.ByteOrder {
	return binary.BigEndian
}

// TransInt16 将字节数组转换为int16数组（大端序）
func (r *ReverseBytesTransform) TransInt16(data []byte, index int, length int) []int16 {
	if len(data) < index+length*2 {
		return nil
	}

	result := make([]int16, length)
	for i := 0; i < length; i++ {
		result[i] = int16(binary.BigEndian.Uint16(data[index+i*2:]))
	}
	return result
}

// TransInt32 将字节数组转换为int32数组（大端序）
func (r *ReverseBytesTransform) TransInt32(data []byte, index int, length int) []int32 {
	if len(data) < index+length*4 {
		return nil
	}

	result := make([]int32, length)
	for i := 0; i < length; i++ {
		result[i] = int32(binary.BigEndian.Uint32(data[index+i*4:]))
	}
	return result
}

// TransSingle 将字节数组转换为float32数组（大端序）
func (r *ReverseBytesTransform) TransSingle(data []byte, index int, length int) []float32 {
	if len(data) < index+length*4 {
		return nil
	}

	result := make([]float32, length)
	for i := 0; i < length; i++ {
		bits := binary.BigEndian.Uint32(data[index+i*4:])
		result[i] = *(*float32)(unsafe.Pointer(&bits))
	}
	return result
}

// TransBytes 将数据转换为字节数组（大端序）
func (r *ReverseBytesTransform) TransBytes(values interface{}) []byte {
	switch v := values.(type) {
	case []int16:
		result := make([]byte, len(v)*2)
		for i, val := range v {
			binary.BigEndian.PutUint16(result[i*2:], uint16(val))
		}
		return result
	case []int32:
		result := make([]byte, len(v)*4)
		for i, val := range v {
			binary.BigEndian.PutUint32(result[i*4:], uint32(val))
		}
		return result
	case []float32:
		result := make([]byte, len(v)*4)
		for i, val := range v {
			bits := *(*uint32)(unsafe.Pointer(&val))
			binary.BigEndian.PutUint32(result[i*4:], bits)
		}
		return result
	case []bool:
		// 按位打包布尔数组
		result := make([]byte, (len(v)+7)/8)
		for i, val := range v {
			if val {
				result[i/8] |= 1 << (i % 8)
			}
		}
		return result
	default:
		return nil
	}
}

// ByteToBoolArray 将字节数组转换为布尔数组
func ByteToBoolArray(data []byte) []bool {
	result := make([]bool, len(data)*8)
	for i, b := range data {
		for j := 0; j < 8; j++ {
			result[i*8+j] = (b & (1 << j)) != 0
		}
	}
	return result
}

// ArrayRemoveBegin 从数组开头移除指定数量的元素
func ArrayRemoveBegin(data []byte, count int) []byte {
	if count >= len(data) {
		return []byte{}
	}
	return data[count:]
}

// ArraySelectMiddle 从数组中选择中间部分
func ArraySelectMiddle(data []byte, index, length int) []byte {
	if index >= len(data) {
		return []byte{}
	}
	end := index + length
	if end > len(data) {
		end = len(data)
	}
	return data[index:end]
}

// ArrayFormat 格式化数组为字符串
func ArrayFormat[T any](array []T) string {
	return fmt.Sprintf("%v", array)
}

// SpliceArray 拼接字节数组
func SpliceArray(arrays ...[]byte) []byte {
	totalLen := 0
	for _, arr := range arrays {
		totalLen += len(arr)
	}

	result := make([]byte, totalLen)
	offset := 0
	for _, arr := range arrays {
		copy(result[offset:], arr)
		offset += len(arr)
	}

	return result
}
