package bacnet

import (
	"encoding/binary"
)

// File Access Service Choices
const (
	ServiceAtomicReadFile  = 0x06
	ServiceAtomicWriteFile = 0x07
)

// File Access Types
const (
	FileAccessStream = 0
	FileAccessRecord = 1
)

// BuildAtomicReadFileAPDU builds an AtomicReadFile request APDU
func BuildAtomicReadFileAPDU(deviceID uint32, objectID uint32, objectType uint16, accessType uint8, startPosition uint32, count uint32) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ObjectID(4) + AccessType(1) + StartPosition(4) + Count(4)
	apdu := make([]byte, 19)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceAtomicReadFile

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[7:9], objectType)
	binary.BigEndian.PutUint16(apdu[9:11], uint16(objectID))

	// Access type
	apdu[11] = accessType

	// Start position
	binary.BigEndian.PutUint32(apdu[12:16], startPosition)

	// Count
	binary.BigEndian.PutUint32(apdu[16:20], count)

	return apdu
}

// BuildAtomicWriteFileAPDU builds an AtomicWriteFile request APDU
func BuildAtomicWriteFileAPDU(deviceID uint32, objectID uint32, objectType uint16, accessType uint8, startPosition uint32, data []byte) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ObjectID(4) + AccessType(1) + StartPosition(4) + Data
	apdu := make([]byte, 15)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceAtomicWriteFile

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[7:9], objectType)
	binary.BigEndian.PutUint16(apdu[9:11], uint16(objectID))

	// Access type
	apdu[11] = accessType

	// Start position
	binary.BigEndian.PutUint32(apdu[12:16], startPosition)

	// Add data
	apdu = append(apdu, data...)

	return apdu
}

// BuildAtomicReadFileStreamAPDU builds an AtomicReadFile request for stream access
func BuildAtomicReadFileStreamAPDU(deviceID uint32, objectID uint32, objectType uint16, startPosition uint32, count uint32) []byte {
	return BuildAtomicReadFileAPDU(deviceID, objectID, objectType, FileAccessStream, startPosition, count)
}

// BuildAtomicReadFileRecordAPDU builds an AtomicReadFile request for record access
func BuildAtomicReadFileRecordAPDU(deviceID uint32, objectID uint32, objectType uint16, startRecord uint32, recordCount uint32) []byte {
	return BuildAtomicReadFileAPDU(deviceID, objectID, objectType, FileAccessRecord, startRecord, recordCount)
}

// BuildAtomicWriteFileStreamAPDU builds an AtomicWriteFile request for stream access
func BuildAtomicWriteFileStreamAPDU(deviceID uint32, objectID uint32, objectType uint16, startPosition uint32, data []byte) []byte {
	return BuildAtomicWriteFileAPDU(deviceID, objectID, objectType, FileAccessStream, startPosition, data)
}

// BuildAtomicWriteFileRecordAPDU builds an AtomicWriteFile request for record access
func BuildAtomicWriteFileRecordAPDU(deviceID uint32, objectID uint32, objectType uint16, startRecord uint32, data []byte) []byte {
	return BuildAtomicWriteFileAPDU(deviceID, objectID, objectType, FileAccessRecord, startRecord, data)
}

// File Object Types
const (
	ObjectTypeFile = 10
)

// File Properties
const (
	PropFileSize         = 0
	PropFileAccessMethod = 1
	PropFileRecordCount  = 2
	PropFileRecordSize   = 3
)

// File Access Methods
const (
	FileAccessMethodRecordAccess = 0
	FileAccessMethodStreamAccess = 1
)
