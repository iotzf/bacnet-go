package bacnet

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// BACnetServer represents a BACnet server instance
type BACnetServer struct {
	DeviceID      uint32
	DeviceName    string
	Port          int
	Interface     string
	conn          *net.UDPConn
	objects       map[uint32]*BACnetObject
	subscriptions map[uint32]*COVSubscription
	invokeID      uint8
	mutex         sync.RWMutex
	running       bool
	stopChan      chan bool
	logger        *log.Logger
}

// BACnetObject represents a BACnet object
type BACnetObject struct {
	ObjectID     uint32
	ObjectType   uint16
	Properties   map[uint32]interface{}
	COVEnabled   bool
	COVThreshold float32
	mutex        sync.RWMutex
}

// COVSubscription represents a COV subscription
type COVSubscription struct {
	ProcessID        uint32
	ClientAddress    *net.UDPAddr
	ObjectID         uint32
	ObjectType       uint16
	Lifetime         uint32
	Confirmed        bool
	LastNotification time.Time
	ExpiresAt        time.Time
}

// NewBACnetServer creates a new BACnet server
func NewBACnetServer(deviceID uint32, deviceName string, port int, iface string) *BACnetServer {
	return &BACnetServer{
		DeviceID:      deviceID,
		DeviceName:    deviceName,
		Port:          port,
		Interface:     iface,
		objects:       make(map[uint32]*BACnetObject),
		subscriptions: make(map[uint32]*COVSubscription),
		invokeID:      1,
		stopChan:      make(chan bool),
		logger:        log.New(log.Writer(), fmt.Sprintf("[Device %d] ", deviceID), log.LstdFlags),
	}
}

// Start starts the BACnet server
func (s *BACnetServer) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.running {
		return fmt.Errorf("server is already running")
	}

	// Create UDP connection
	addr := &net.UDPAddr{Port: s.Port}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return fmt.Errorf("failed to create UDP connection: %v", err)
	}
	s.conn = conn

	// Initialize default objects
	s.initializeDefaultObjects()

	s.running = true
	s.logger.Printf("BACnet server started on port %d", s.Port)

	// Start message handler
	go s.handleMessages()

	// Start COV notification handler
	go s.handleCOVNotifications()

	return nil
}

// Stop stops the BACnet server
func (s *BACnetServer) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.running {
		return fmt.Errorf("server is not running")
	}

	s.running = false
	close(s.stopChan)

	if s.conn != nil {
		s.conn.Close()
	}

	s.logger.Printf("BACnet server stopped")
	return nil
}

// initializeDefaultObjects initializes default BACnet objects
func (s *BACnetServer) initializeDefaultObjects() {
	// Device object
	deviceObj := &BACnetObject{
		ObjectID:   s.DeviceID,
		ObjectType: ObjectTypeDevice,
		Properties: map[uint32]interface{}{
			PropObjectName:       s.DeviceName,
			PropObjectType:       ObjectTypeDevice,
			PropDeviceType:       uint32(0),
			PropFirmwareRevision: "1.0.0",
			PropVendorName:       "BACnet Go Server",
			PropVendorIdentifier: uint32(0x1234),
			PropModelName:        "BACnet Go Device",
			PropDescription:      "BACnet Go implementation server",
		},
		COVEnabled: false,
	}
	s.objects[s.DeviceID] = deviceObj

	// Add some sample objects
	s.addAnalogInput(1001, "Temperature Sensor", 25.5)
	s.addAnalogOutput(2001, "Heater Control", 0.0)
	s.addBinaryInput(3001, "Door Sensor", false)
	s.addBinaryOutput(4001, "Light Control", false)
}

// addAnalogInput adds an analog input object
func (s *BACnetServer) addAnalogInput(objectID uint32, name string, value float32) {
	obj := &BACnetObject{
		ObjectID:   objectID,
		ObjectType: ObjectTypeAnalogInput,
		Properties: map[uint32]interface{}{
			PropObjectName:   name,
			PropObjectType:   ObjectTypeAnalogInput,
			PropPresentValue: value,
			PropDescription:  fmt.Sprintf("Analog Input %d", objectID),
			PropUnits:        uint32(62), // Degrees Celsius
		},
		COVEnabled:   true,
		COVThreshold: 0.1,
	}
	s.objects[objectID] = obj
}

// addAnalogOutput adds an analog output object
func (s *BACnetServer) addAnalogOutput(objectID uint32, name string, value float32) {
	obj := &BACnetObject{
		ObjectID:   objectID,
		ObjectType: ObjectTypeAnalogOutput,
		Properties: map[uint32]interface{}{
			PropObjectName:   name,
			PropObjectType:   ObjectTypeAnalogOutput,
			PropPresentValue: value,
			PropDescription:  fmt.Sprintf("Analog Output %d", objectID),
			PropUnits:        uint32(62), // Degrees Celsius
		},
		COVEnabled:   true,
		COVThreshold: 0.1,
	}
	s.objects[objectID] = obj
}

// addBinaryInput adds a binary input object
func (s *BACnetServer) addBinaryInput(objectID uint32, name string, value bool) {
	obj := &BACnetObject{
		ObjectID:   objectID,
		ObjectType: ObjectTypeBinaryInput,
		Properties: map[uint32]interface{}{
			PropObjectName:   name,
			PropObjectType:   ObjectTypeBinaryInput,
			PropPresentValue: value,
			PropDescription:  fmt.Sprintf("Binary Input %d", objectID),
		},
		COVEnabled: true,
	}
	s.objects[objectID] = obj
}

// addBinaryOutput adds a binary output object
func (s *BACnetServer) addBinaryOutput(objectID uint32, name string, value bool) {
	obj := &BACnetObject{
		ObjectID:   objectID,
		ObjectType: ObjectTypeBinaryOutput,
		Properties: map[uint32]interface{}{
			PropObjectName:   name,
			PropObjectType:   ObjectTypeBinaryOutput,
			PropPresentValue: value,
			PropDescription:  fmt.Sprintf("Binary Output %d", objectID),
		},
		COVEnabled: true,
	}
	s.objects[objectID] = obj
}

// handleMessages handles incoming BACnet messages
func (s *BACnetServer) handleMessages() {
	buffer := make([]byte, 1024)

	for s.running {
		s.conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		n, addr, err := s.conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			if s.running {
				s.logger.Printf("Read error: %v", err)
			}
			continue
		}

		s.logger.Printf("Received %d bytes from %s: %x", n, addr, buffer[:n])

		// Process the message
		go s.processMessage(buffer[:n], addr)
	}
}

// processMessage processes a received BACnet message
func (s *BACnetServer) processMessage(data []byte, addr *net.UDPAddr) {
	if len(data) < 8 {
		s.logger.Printf("Message too short: %d bytes", len(data))
		return
	}

	// Parse BVLC header
	if data[0] != 0x81 {
		s.logger.Printf("Invalid BVLC type: 0x%02x", data[0])
		return
	}

	bvlcFunction := data[1]
	bvlcLength := binary.BigEndian.Uint16(data[2:4])

	if int(bvlcLength) != len(data) {
		s.logger.Printf("BVLC length mismatch: expected %d, got %d", bvlcLength, len(data))
		return
	}

	// Parse NPDU
	npduStart := 4
	if npduStart+2 > len(data) {
		s.logger.Printf("Invalid NPDU")
		return
	}

	npduVersion := data[npduStart]
	npduControl := data[npduStart+1]

	if npduVersion != 0x01 {
		s.logger.Printf("Invalid NPDU version: 0x%02x", npduVersion)
		return
	}

	// Parse APDU
	apduStart := npduStart + 2
	if apduStart >= len(data) {
		s.logger.Printf("No APDU data")
		return
	}

	apduData := data[apduStart:]
	s.processAPDU(apduData, addr)
}

// processAPDU processes the APDU part of a BACnet message
func (s *BACnetServer) processAPDU(apduData []byte, addr *net.UDPAddr) {
	if len(apduData) < 1 {
		s.logger.Printf("APDU too short")
		return
	}

	apduType := apduData[0]

	switch apduType {
	case 0x00: // Confirmed-Request
		s.handleConfirmedRequest(apduData, addr)
	case 0x10: // Unconfirmed-Request
		s.handleUnconfirmedRequest(apduData, addr)
	default:
		s.logger.Printf("Unknown APDU type: 0x%02x", apduType)
	}
}

// handleConfirmedRequest handles confirmed requests
func (s *BACnetServer) handleConfirmedRequest(apduData []byte, addr *net.UDPAddr) {
	if len(apduData) < 3 {
		s.logger.Printf("Confirmed request too short")
		return
	}

	invokeID := apduData[1]
	serviceChoice := apduData[2]

	s.logger.Printf("Handling confirmed request: service %d, invoke ID %d", serviceChoice, invokeID)

	switch serviceChoice {
	case ServiceReadProperty:
		s.handleReadProperty(apduData, addr, invokeID)
	case ServiceWriteProperty:
		s.handleWriteProperty(apduData, addr, invokeID)
	case ServiceDeviceCommunicationControl:
		s.handleDeviceCommunicationControl(apduData, addr, invokeID)
	case ServiceReinitializeDevice:
		s.handleReinitializeDevice(apduData, addr, invokeID)
	case ServiceSubscribeCOV:
		s.handleSubscribeCOV(apduData, addr, invokeID)
	case ServiceUnsubscribeCOV:
		s.handleUnsubscribeCOV(apduData, addr, invokeID)
	case ServiceAtomicReadFile:
		s.handleAtomicReadFile(apduData, addr, invokeID)
	case ServiceAtomicWriteFile:
		s.handleAtomicWriteFile(apduData, addr, invokeID)
	default:
		s.logger.Printf("Unknown service choice: %d", serviceChoice)
		s.sendErrorResponse(addr, invokeID, serviceChoice, 0, 0) // Unknown service
	}
}

// handleUnconfirmedRequest handles unconfirmed requests
func (s *BACnetServer) handleUnconfirmedRequest(apduData []byte, addr *net.UDPAddr) {
	if len(apduData) < 2 {
		s.logger.Printf("Unconfirmed request too short")
		return
	}

	serviceChoice := apduData[1]

	s.logger.Printf("Handling unconfirmed request: service %d", serviceChoice)

	switch serviceChoice {
	case UnconfirmedWhoIs:
		s.handleWhoIs(apduData, addr)
	default:
		s.logger.Printf("Unknown unconfirmed service choice: %d", serviceChoice)
	}
}

// sendResponse sends a response to a client
func (s *BACnetServer) sendResponse(addr *net.UDPAddr, apdu []byte) {
	// Build BVLC header
	bvlc := BuildBVLC(BVLCFuncOriginalBroadcastNPDU, len(apdu)+2)

	// Build NPDU
	npdu := BuildNPDU()

	// Combine all parts
	frame := append(bvlc, npdu...)
	frame = append(frame, apdu...)

	s.logger.Printf("Sending response (%d bytes) to %s: %x", len(frame), addr, frame)

	_, err := s.conn.WriteToUDP(frame, addr)
	if err != nil {
		s.logger.Printf("Failed to send response: %v", err)
	}
}

// sendErrorResponse sends an error response
func (s *BACnetServer) sendErrorResponse(addr *net.UDPAddr, invokeID uint8, serviceChoice uint8, errorClass uint8, errorCode uint8) {
	apdu := make([]byte, 5)
	apdu[0] = 0x50 // Error
	apdu[1] = invokeID
	apdu[2] = serviceChoice
	apdu[3] = errorClass
	apdu[4] = errorCode

	s.sendResponse(addr, apdu)
}

// sendSimpleACK sends a simple ACK response
func (s *BACnetServer) sendSimpleACK(addr *net.UDPAddr, invokeID uint8, serviceChoice uint8) {
	apdu := make([]byte, 3)
	apdu[0] = 0x20 // Simple ACK
	apdu[1] = invokeID
	apdu[2] = serviceChoice

	s.sendResponse(addr, apdu)
}

// sendComplexACK sends a complex ACK response
func (s *BACnetServer) sendComplexACK(addr *net.UDPAddr, invokeID uint8, serviceChoice uint8, data []byte) {
	apdu := make([]byte, 3+len(data))
	apdu[0] = 0x30 // Complex ACK
	apdu[1] = invokeID
	apdu[2] = serviceChoice
	copy(apdu[3:], data)

	s.sendResponse(addr, apdu)
}

// GetObjectList returns the list of objects
func (s *BACnetServer) GetObjectList() []uint32 {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	objects := make([]uint32, 0, len(s.objects))
	for objectID := range s.objects {
		objects = append(objects, objectID)
	}
	return objects
}

// GetObject returns an object by ID
func (s *BACnetServer) GetObject(objectID uint32) *BACnetObject {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.objects[objectID]
}

// SetObjectProperty sets a property value for an object
func (s *BACnetServer) SetObjectProperty(objectID uint32, propertyID uint32, value interface{}) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	obj, exists := s.objects[objectID]
	if !exists {
		return fmt.Errorf("object %d not found", objectID)
	}

	obj.mutex.Lock()
	defer obj.mutex.Unlock()

	// Check if value changed for COV
	oldValue, exists := obj.Properties[propertyID]
	if exists && oldValue == value {
		return nil // No change
	}

	obj.Properties[propertyID] = value

	// Trigger COV notifications if enabled
	if obj.COVEnabled && propertyID == PropPresentValue {
		s.triggerCOVNotifications(objectID, obj.ObjectType, propertyID, value)
	}

	return nil
}

// triggerCOVNotifications triggers COV notifications for an object
func (s *BACnetServer) triggerCOVNotifications(objectID uint32, objectType uint16, propertyID uint32, value interface{}) {
	for _, subscription := range s.subscriptions {
		if subscription.ObjectID == objectID && subscription.ObjectType == objectType {
			if time.Now().Before(subscription.ExpiresAt) {
				s.sendCOVNotification(subscription, propertyID, value)
			}
		}
	}
}

// sendCOVNotification sends a COV notification
func (s *BACnetServer) sendCOVNotification(subscription *COVSubscription, propertyID uint32, value interface{}) {
	// Build COV notification APDU
	apdu := make([]byte, 17)
	apdu[0] = COVNotificationUnconfirmed
	apdu[1] = uint8(subscription.ProcessID)
	binary.BigEndian.PutUint32(apdu[2:6], subscription.ProcessID)
	binary.BigEndian.PutUint32(apdu[6:10], s.DeviceID)
	binary.BigEndian.PutUint32(apdu[10:14], subscription.ObjectID)
	binary.BigEndian.PutUint32(apdu[14:18], subscription.Lifetime)

	// Add property value
	valueBytes := encodePropertyValue(value)
	apdu = append(apdu, valueBytes...)

	s.sendResponse(subscription.ClientAddress, apdu)
	subscription.LastNotification = time.Now()
}

// handleCOVNotifications handles COV notification cleanup
func (s *BACnetServer) handleCOVNotifications() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.cleanupExpiredSubscriptions()
		}
	}
}

// cleanupExpiredSubscriptions removes expired COV subscriptions
func (s *BACnetServer) cleanupExpiredSubscriptions() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	for processID, subscription := range s.subscriptions {
		if now.After(subscription.ExpiresAt) {
			delete(s.subscriptions, processID)
			s.logger.Printf("Removed expired COV subscription %d", processID)
		}
	}
}
