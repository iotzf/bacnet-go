package bacnet

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// ServiceHandler handles BACnet service requests
type ServiceHandler struct {
	server        *BACnetServer
	deviceManager *DeviceManager
	validator     *PropertyValidator
}

// NewServiceHandler creates a new service handler
func NewServiceHandler(server *BACnetServer, deviceManager *DeviceManager) *ServiceHandler {
	return &ServiceHandler{
		server:        server,
		deviceManager: deviceManager,
		validator:     &PropertyValidator{},
	}
}

// handleReadProperty handles ReadProperty requests
func (s *BACnetServer) handleReadProperty(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 8 {
		s.logger.Printf("ReadProperty request too short")
		s.sendErrorResponse(addr, invokeID, ServiceReadProperty, 0, 0)
		return
	}

	// Parse object ID
	objectType := binary.BigEndian.Uint16(apduData[3:5])
	objectID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	propertyID := uint32(apduData[7])

	s.logger.Printf("ReadProperty: object %d (type %d), property %d", objectID, objectType, propertyID)

	// Get object
	obj, exists := s.objects[objectID]
	if !exists {
		s.logger.Printf("Object %d not found", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceReadProperty, 2, 2) // Object Error: Unknown Object
		return
	}

	// Get property value
	obj.mutex.RLock()
	value, exists := obj.Properties[propertyID]
	obj.mutex.RUnlock()

	if !exists {
		s.logger.Printf("Property %d not found in object %d", propertyID, objectID)
		s.sendErrorResponse(addr, invokeID, ServiceReadProperty, 3, 1) // Property Error: Unknown Property
		return
	}

	// Build response
	response := s.buildReadPropertyResponse(objectID, objectType, propertyID, value)
	s.sendComplexACK(addr, invokeID, ServiceReadProperty, response)
}

// handleWriteProperty handles WriteProperty requests
func (s *BACnetServer) handleWriteProperty(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 8 {
		s.logger.Printf("WriteProperty request too short")
		s.sendErrorResponse(addr, invokeID, ServiceWriteProperty, 0, 0)
		return
	}

	// Parse object ID
	objectType := binary.BigEndian.Uint16(apduData[3:5])
	objectID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	propertyID := uint32(apduData[7])

	s.logger.Printf("WriteProperty: object %d (type %d), property %d", objectID, objectType, propertyID)

	// Get object
	obj, exists := s.objects[objectID]
	if !exists {
		s.logger.Printf("Object %d not found", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceWriteProperty, 2, 2) // Object Error: Unknown Object
		return
	}

	// Check if object is read-only
	if obj.ReadOnly {
		s.logger.Printf("Object %d is read-only", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceWriteProperty, 3, 2) // Property Error: Write Access Denied
		return
	}

	// Parse property value
	value, err := s.parsePropertyValue(apduData[8:])
	if err != nil {
		s.logger.Printf("Failed to parse property value: %v", err)
		s.sendErrorResponse(addr, invokeID, ServiceWriteProperty, 3, 3) // Property Error: Invalid Data Type
		return
	}

	// Validate property value
	validator := &PropertyValidator{}
	if err := validator.ValidateProperty(propertyID, value); err != nil {
		s.logger.Printf("Property validation failed: %v", err)
		s.sendErrorResponse(addr, invokeID, ServiceWriteProperty, 3, 3) // Property Error: Invalid Data Type
		return
	}

	// Set property value
	oldValue, _ := obj.GetProperty(propertyID)
	obj.SetProperty(propertyID, value)

	// Trigger COV notifications if enabled
	if obj.COVEnabled && propertyID == PropPresentValue {
		s.triggerCOVNotifications(objectID, obj.ObjectType, propertyID, value)
	}

	s.logger.Printf("Property %d set to %v (was %v)", propertyID, value, oldValue)

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceWriteProperty)
}

// handleDeviceCommunicationControl handles DeviceCommunicationControl requests
func (s *BACnetServer) handleDeviceCommunicationControl(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 9 {
		s.logger.Printf("DeviceCommunicationControl request too short")
		s.sendErrorResponse(addr, invokeID, ServiceDeviceCommunicationControl, 0, 0)
		return
	}

	// Parse device ID
	deviceID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	enable := apduData[7] == 0
	duration := binary.BigEndian.Uint16(apduData[8:10])

	s.logger.Printf("DeviceCommunicationControl: device %d, enable %t, duration %d", deviceID, enable, duration)

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceDeviceCommunicationControl, 1, 2) // Device Error: Unknown Device
		return
	}

	// Handle communication control
	if enable {
		s.logger.Printf("Device communication enabled")
	} else {
		s.logger.Printf("Device communication disabled for %d seconds", duration)
	}

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceDeviceCommunicationControl)
}

// handleReinitializeDevice handles ReinitializeDevice requests
func (s *BACnetServer) handleReinitializeDevice(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 7 {
		s.logger.Printf("ReinitializeDevice request too short")
		s.sendErrorResponse(addr, invokeID, ServiceReinitializeDevice, 0, 0)
		return
	}

	// Parse device ID
	deviceID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	reinitType := apduData[7]

	s.logger.Printf("ReinitializeDevice: device %d, type %d", deviceID, reinitType)

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceReinitializeDevice, 1, 2) // Device Error: Unknown Device
		return
	}

	// Handle reinitialize
	switch reinitType {
	case ReinitColdStart:
		s.logger.Printf("Cold start reinitialize requested")
	case ReinitWarmStart:
		s.logger.Printf("Warm start reinitialize requested")
	case ReinitWarmStartWithState:
		s.logger.Printf("Warm start with state reinitialize requested")
	case ReinitColdStartWithState:
		s.logger.Printf("Cold start with state reinitialize requested")
	default:
		s.logger.Printf("Unknown reinitialize type: %d", reinitType)
		s.sendErrorResponse(addr, invokeID, ServiceReinitializeDevice, 3, 3) // Property Error: Invalid Data Type
		return
	}

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceReinitializeDevice)
}

// handleSubscribeCOV handles SubscribeCOV requests
func (s *BACnetServer) handleSubscribeCOV(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 15 {
		s.logger.Printf("SubscribeCOV request too short")
		s.sendErrorResponse(addr, invokeID, ServiceSubscribeCOV, 0, 0)
		return
	}

	// Parse request
	processID := binary.BigEndian.Uint32(apduData[3:7])
	deviceID := uint32(binary.BigEndian.Uint16(apduData[7:9]))
	objectType := binary.BigEndian.Uint16(apduData[9:11])
	objectID := uint32(binary.BigEndian.Uint16(apduData[11:13]))
	lifetime := binary.BigEndian.Uint32(apduData[13:17])

	s.logger.Printf("SubscribeCOV: process %d, device %d, object %d (type %d), lifetime %d",
		processID, deviceID, objectID, objectType, lifetime)

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceSubscribeCOV, 1, 2) // Device Error: Unknown Device
		return
	}

	// Check if object exists
	obj, exists := s.objects[objectID]
	if !exists {
		s.logger.Printf("Object %d not found", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceSubscribeCOV, 2, 2) // Object Error: Unknown Object
		return
	}

	// Check if COV is enabled for this object
	if !obj.COVEnabled {
		s.logger.Printf("COV not enabled for object %d", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceSubscribeCOV, 2, 3) // Object Error: COV Not Supported
		return
	}

	// Create subscription
	subscription := &COVSubscription{
		ProcessID:     processID,
		ClientAddress: addr,
		ObjectID:      objectID,
		ObjectType:    objectType,
		Lifetime:      lifetime,
		Confirmed:     true,
		ExpiresAt:     time.Now().Add(time.Duration(lifetime) * time.Second),
	}

	s.mutex.Lock()
	s.subscriptions[processID] = subscription
	s.mutex.Unlock()

	s.logger.Printf("COV subscription created: process %d, object %d", processID, objectID)

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceSubscribeCOV)
}

// handleUnsubscribeCOV handles UnsubscribeCOV requests
func (s *BACnetServer) handleUnsubscribeCOV(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 11 {
		s.logger.Printf("UnsubscribeCOV request too short")
		s.sendErrorResponse(addr, invokeID, ServiceUnsubscribeCOV, 0, 0)
		return
	}

	// Parse request
	processID := binary.BigEndian.Uint32(apduData[3:7])
	deviceID := uint32(binary.BigEndian.Uint16(apduData[7:9]))
	objectType := binary.BigEndian.Uint16(apduData[9:11])
	objectID := uint32(binary.BigEndian.Uint16(apduData[11:13]))

	s.logger.Printf("UnsubscribeCOV: process %d, device %d, object %d (type %d)",
		processID, deviceID, objectID, objectType)

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceUnsubscribeCOV, 1, 2) // Device Error: Unknown Device
		return
	}

	// Remove subscription
	s.mutex.Lock()
	_, exists := s.subscriptions[processID]
	if exists {
		delete(s.subscriptions, processID)
		s.logger.Printf("COV subscription removed: process %d", processID)
	}
	s.mutex.Unlock()

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceUnsubscribeCOV)
}

// handleAtomicReadFile handles AtomicReadFile requests
func (s *BACnetServer) handleAtomicReadFile(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 19 {
		s.logger.Printf("AtomicReadFile request too short")
		s.sendErrorResponse(addr, invokeID, ServiceAtomicReadFile, 0, 0)
		return
	}

	// Parse request
	deviceID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	objectType := binary.BigEndian.Uint16(apduData[7:9])
	objectID := uint32(binary.BigEndian.Uint16(apduData[9:11]))
	accessType := apduData[11]
	startPosition := binary.BigEndian.Uint32(apduData[12:16])
	count := binary.BigEndian.Uint32(apduData[16:20])

	s.logger.Printf("AtomicReadFile: device %d, object %d (type %d), access %d, start %d, count %d",
		deviceID, objectID, objectType, accessType, startPosition, count)

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicReadFile, 1, 2) // Device Error: Unknown Device
		return
	}

	// Check if object exists
	obj, exists := s.objects[objectID]
	if !exists {
		s.logger.Printf("Object %d not found", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicReadFile, 2, 2) // Object Error: Unknown Object
		return
	}

	// Check if it's a file object
	if obj.ObjectType != ObjectTypeFile {
		s.logger.Printf("Object %d is not a file object", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicReadFile, 2, 3) // Object Error: Object Type Not Supported
		return
	}

	// Get file data (simplified - in real implementation, this would read from actual file)
	fileData := []byte("Hello BACnet File Access! This is a sample file content.")

	if startPosition >= uint32(len(fileData)) {
		s.logger.Printf("Start position %d exceeds file size %d", startPosition, len(fileData))
		s.sendErrorResponse(addr, invokeID, ServiceAtomicReadFile, 3, 3) // Property Error: Invalid Data Type
		return
	}

	// Calculate end position
	endPosition := startPosition + count
	if endPosition > uint32(len(fileData)) {
		endPosition = uint32(len(fileData))
	}

	// Extract requested data
	data := fileData[startPosition:endPosition]
	endOfFile := endPosition >= uint32(len(fileData))

	// Build response
	response := s.buildAtomicReadFileResponse(objectID, objectType, accessType, startPosition, data, endOfFile)
	s.sendComplexACK(addr, invokeID, ServiceAtomicReadFile, response)
}

// handleAtomicWriteFile handles AtomicWriteFile requests
func (s *BACnetServer) handleAtomicWriteFile(apduData []byte, addr *net.UDPAddr, invokeID uint8) {
	if len(apduData) < 16 {
		s.logger.Printf("AtomicWriteFile request too short")
		s.sendErrorResponse(addr, invokeID, ServiceAtomicWriteFile, 0, 0)
		return
	}

	// Parse request
	deviceID := uint32(binary.BigEndian.Uint16(apduData[5:7]))
	objectType := binary.BigEndian.Uint16(apduData[7:9])
	objectID := uint32(binary.BigEndian.Uint16(apduData[9:11]))
	accessType := apduData[11]
	startPosition := binary.BigEndian.Uint32(apduData[12:16])
	data := apduData[16:]

	s.logger.Printf("AtomicWriteFile: device %d, object %d (type %d), access %d, start %d, data %d bytes",
		deviceID, objectID, objectType, accessType, startPosition, len(data))

	if deviceID != s.DeviceID {
		s.logger.Printf("Device ID mismatch: expected %d, got %d", s.DeviceID, deviceID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicWriteFile, 1, 2) // Device Error: Unknown Device
		return
	}

	// Check if object exists
	obj, exists := s.objects[objectID]
	if !exists {
		s.logger.Printf("Object %d not found", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicWriteFile, 2, 2) // Object Error: Unknown Object
		return
	}

	// Check if it's a file object
	if obj.ObjectType != ObjectTypeFile {
		s.logger.Printf("Object %d is not a file object", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicWriteFile, 2, 3) // Object Error: Object Type Not Supported
		return
	}

	// Check if file is read-only
	if obj.ReadOnly {
		s.logger.Printf("File object %d is read-only", objectID)
		s.sendErrorResponse(addr, invokeID, ServiceAtomicWriteFile, 3, 2) // Property Error: Write Access Denied
		return
	}

	// In a real implementation, this would write to actual file
	s.logger.Printf("File write: position %d, data %d bytes", startPosition, len(data))

	// Send simple ACK
	s.sendSimpleACK(addr, invokeID, ServiceAtomicWriteFile)
}

// handleWhoIs handles Who-Is requests
func (s *BACnetServer) handleWhoIs(apduData []byte, addr *net.UDPAddr) {
	s.logger.Printf("Who-Is request from %s", addr)

	// Send I-Am response
	s.sendIAmResponse(addr)
}

// sendIAmResponse sends an I-Am response
func (s *BACnetServer) sendIAmResponse(addr *net.UDPAddr) {
	// Build I-Am APDU
	apdu := make([]byte, 12)
	apdu[0] = 0x10 // Unconfirmed-Request
	apdu[1] = 0x0a // I-Am
	apdu[2] = uint8(s.DeviceID >> 8)
	apdu[3] = uint8(s.DeviceID)
	apdu[4] = uint8(s.DeviceID >> 8)
	apdu[5] = uint8(s.DeviceID)
	apdu[6] = uint8(s.DeviceID >> 8)
	apdu[7] = uint8(s.DeviceID)
	apdu[8] = uint8(s.DeviceID >> 8)
	apdu[9] = uint8(s.DeviceID)
	apdu[10] = uint8(s.DeviceID >> 8)
	apdu[11] = uint8(s.DeviceID)

	// Build BVLC header
	bvlc := BuildBVLC(BVLCFuncOriginalBroadcastNPDU, len(apdu)+2)

	// Build NPDU
	npdu := BuildNPDU()

	// Combine all parts
	frame := append(bvlc, npdu...)
	frame = append(frame, apdu...)

	s.logger.Printf("Sending I-Am response (%d bytes) to %s: %x", len(frame), addr, frame)

	_, err := s.conn.WriteToUDP(frame, addr)
	if err != nil {
		s.logger.Printf("Failed to send I-Am response: %v", err)
	}
}

// buildReadPropertyResponse builds a ReadProperty response
func (s *BACnetServer) buildReadPropertyResponse(objectID uint32, objectType uint16, propertyID uint32, value interface{}) []byte {
	response := make([]byte, 8)

	// Object ID
	binary.BigEndian.PutUint16(response[0:2], objectType)
	binary.BigEndian.PutUint16(response[2:4], uint16(objectID))

	// Property ID
	response[4] = byte(propertyID)

	// Property value
	valueBytes := encodePropertyValue(value)
	response = append(response, valueBytes...)

	return response
}

// buildAtomicReadFileResponse builds an AtomicReadFile response
func (s *BACnetServer) buildAtomicReadFileResponse(objectID uint32, objectType uint16, accessType uint8, startPosition uint32, data []byte, endOfFile bool) []byte {
	response := make([]byte, 13)

	// Object ID
	binary.BigEndian.PutUint16(response[0:2], objectType)
	binary.BigEndian.PutUint16(response[2:4], uint16(objectID))

	// Access type
	response[4] = accessType

	// Start position
	binary.BigEndian.PutUint32(response[5:9], startPosition)

	// Data
	response = append(response, data...)

	// End of file indicator
	if endOfFile {
		response = append(response, 0x91, 0x01) // Boolean true
	}

	return response
}

// parsePropertyValue parses a property value from APDU data
func (s *BACnetServer) parsePropertyValue(data []byte) (interface{}, error) {
	if len(data) < 1 {
		return nil, fmt.Errorf("no data to parse")
	}

	// Look for opening tag
	pos := 0
	if data[pos] == 0x4e { // Opening tag
		pos++
	}

	if pos >= len(data) {
		return nil, fmt.Errorf("insufficient data for value tag")
	}

	tag := data[pos]
	pos++

	switch tag {
	case 0x21: // Unsigned integer
		if pos+4 > len(data) {
			return nil, fmt.Errorf("insufficient data for unsigned integer")
		}
		value := binary.BigEndian.Uint32(data[pos : pos+4])
		return value, nil

	case 0x22: // Signed integer
		if pos+4 > len(data) {
			return nil, fmt.Errorf("insufficient data for signed integer")
		}
		value := int32(binary.BigEndian.Uint32(data[pos : pos+4]))
		return value, nil

	case 0x44: // Real (float)
		if pos+4 > len(data) {
			return nil, fmt.Errorf("insufficient data for real")
		}
		value := binary.BigEndian.Uint32(data[pos : pos+4])
		return value, nil

	case 0x91: // Boolean
		if pos >= len(data) {
			return nil, fmt.Errorf("insufficient data for boolean")
		}
		value := data[pos] != 0
		return value, nil

	case 0x4e: // Character string
		if pos >= len(data) {
			return nil, fmt.Errorf("insufficient data for string length")
		}
		length := int(data[pos])
		pos++
		if pos+length > len(data) {
			return nil, fmt.Errorf("insufficient data for string")
		}
		value := string(data[pos : pos+length])
		return value, nil

	default:
		return nil, fmt.Errorf("unsupported value type: 0x%02x", tag)
	}
}
