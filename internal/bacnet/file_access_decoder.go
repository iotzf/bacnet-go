package bacnet

import (
	"encoding/binary"
	"fmt"
)

// FileAccessResponse represents a file access response from a device
type FileAccessResponse struct {
	InvokeID      uint8  // 调用ID
	ServiceType   uint8  // 服务类型
	DeviceID      uint32 // 设备ID
	ObjectID      uint32 // 对象ID
	ObjectType    uint16 // 对象类型
	AccessType    uint8  // 访问类型
	StartPosition uint32 // 起始位置
	FileData      []byte // 文件数据
	EndOfFile     bool   // 是否到达文件末尾
	ErrorClass    uint8  // 错误类 (如果有错误)
	ErrorCode     uint8  // 错误代码 (如果有错误)
}

// FileAccessResponseDecoder decodes file access response APDUs
type FileAccessResponseDecoder struct {
	data []byte
	pos  int
}

// NewFileAccessResponseDecoder creates a new decoder for file access responses
func NewFileAccessResponseDecoder(data []byte) *FileAccessResponseDecoder {
	return &FileAccessResponseDecoder{
		data: data,
		pos:  0,
	}
}

// DecodeFileAccessResponse decodes a file access response from APDU data
func (d *FileAccessResponseDecoder) DecodeFileAccessResponse() (*FileAccessResponse, error) {
	response := &FileAccessResponse{}

	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for file access response")
	}

	// Check APDU type
	apduType := d.data[0]
	if apduType != 0x30 { // Complex ACK
		return nil, fmt.Errorf("invalid file access response APDU type: 0x%02x", apduType)
	}

	// Get invoke ID
	response.InvokeID = d.data[1]
	d.pos = 2

	// Get service choice
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for service choice")
	}
	response.ServiceType = d.data[d.pos]
	d.pos++

	// Decode device ID
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for device ID")
	}
	response.DeviceID = uint32(binary.BigEndian.Uint16(d.data[d.pos+2 : d.pos+4]))
	d.pos += 4

	// Decode object ID
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for object ID")
	}
	response.ObjectType = binary.BigEndian.Uint16(d.data[d.pos : d.pos+2])
	response.ObjectID = uint32(binary.BigEndian.Uint16(d.data[d.pos+2 : d.pos+4]))
	d.pos += 4

	// Decode access type
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for access type")
	}
	response.AccessType = d.data[d.pos]
	d.pos++

	// Decode start position
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for start position")
	}
	response.StartPosition = binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
	d.pos += 4

	// Check if this is an error response
	if d.pos < len(d.data) && d.data[d.pos] == 0x91 { // Error tag
		d.pos++ // Skip error tag
		if d.pos+2 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for error information")
		}
		response.ErrorClass = d.data[d.pos]
		response.ErrorCode = d.data[d.pos+1]
		return response, nil
	}

	// Decode file data
	if d.pos < len(d.data) {
		response.FileData = d.data[d.pos:]
	}

	// Check for end of file indicator
	if len(response.FileData) > 0 {
		// Look for end of file tag (0x91 0x01)
		for i := 0; i < len(response.FileData)-1; i++ {
			if response.FileData[i] == 0x91 && response.FileData[i+1] == 0x01 {
				response.EndOfFile = true
				response.FileData = response.FileData[:i]
				break
			}
		}
	}

	return response, nil
}

// ParseFileAccessResponse parses a file access response from raw APDU data
func ParseFileAccessResponse(apduData []byte) (*FileAccessResponse, error) {
	decoder := NewFileAccessResponseDecoder(apduData)
	return decoder.DecodeFileAccessResponse()
}

// String returns a human-readable representation of the file access response
func (f *FileAccessResponse) String() string {
	result := fmt.Sprintf("File Access Response:\n")
	result += fmt.Sprintf("  Invoke ID: %d\n", f.InvokeID)
	result += fmt.Sprintf("  Service Type: %d (%s)\n", f.ServiceType, getFileAccessServiceName(f.ServiceType))
	result += fmt.Sprintf("  Device ID: %d\n", f.DeviceID)
	result += fmt.Sprintf("  Object ID: %d (Type: %s)\n", f.ObjectID, GetObjectTypeName(f.ObjectType))
	result += fmt.Sprintf("  Access Type: %d (%s)\n", f.AccessType, getFileAccessTypeName(f.AccessType))
	result += fmt.Sprintf("  Start Position: %d\n", f.StartPosition)

	if f.ErrorClass != 0 || f.ErrorCode != 0 {
		result += fmt.Sprintf("  Error Class: %d\n", f.ErrorClass)
		result += fmt.Sprintf("  Error Code: %d\n", f.ErrorCode)
		result += fmt.Sprintf("  Error: %s\n", getErrorMessage(f.ErrorClass, f.ErrorCode))
		result += fmt.Sprintf("  Status: FAILED\n")
	} else {
		result += fmt.Sprintf("  Data Length: %d bytes\n", len(f.FileData))
		result += fmt.Sprintf("  End of File: %t\n", f.EndOfFile)
		result += fmt.Sprintf("  Status: SUCCESS\n")

		if len(f.FileData) > 0 {
			result += fmt.Sprintf("  Data Preview: %x\n", f.FileData[:min(16, len(f.FileData))])
			if len(f.FileData) > 16 {
				result += fmt.Sprintf("  ... (%d more bytes)\n", len(f.FileData)-16)
			}
		}
	}

	return result
}

// getFileAccessServiceName returns the name of a file access service
func getFileAccessServiceName(serviceType uint8) string {
	switch serviceType {
	case ServiceAtomicReadFile:
		return "AtomicReadFile"
	case ServiceAtomicWriteFile:
		return "AtomicWriteFile"
	default:
		return fmt.Sprintf("Unknown Service %d", serviceType)
	}
}

// getFileAccessTypeName returns the name of a file access type
func getFileAccessTypeName(accessType uint8) string {
	switch accessType {
	case FileAccessStream:
		return "Stream Access"
	case FileAccessRecord:
		return "Record Access"
	default:
		return fmt.Sprintf("Unknown Access Type %d", accessType)
	}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
