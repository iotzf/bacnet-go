package bacnet

import (
	"encoding/binary"
	"fmt"
)

// COVNotification represents a COV notification received from a device
type COVNotification struct {
	ProcessID        uint32                 // 订阅进程ID
	InitiatingDevice uint32                 // 发起设备ID
	MonitoredObject  uint32                 // 被监控对象ID
	TimeRemaining    uint32                 // 剩余时间
	ListOfValues     map[uint32]interface{} // 属性值列表
}

// COVNotificationDecoder decodes COV notification APDUs
type COVNotificationDecoder struct {
	data []byte
	pos  int
}

// NewCOVNotificationDecoder creates a new decoder for COV notifications
func NewCOVNotificationDecoder(data []byte) *COVNotificationDecoder {
	return &COVNotificationDecoder{
		data: data,
		pos:  0,
	}
}

// DecodeCOVNotification decodes a COV notification from APDU data
func (d *COVNotificationDecoder) DecodeCOVNotification() (*COVNotification, error) {
	notification := &COVNotification{
		ListOfValues: make(map[uint32]interface{}),
	}

	// Check APDU type (should be 0x02 for Unconfirmed-COV-Notification or 0x03 for Confirmed-COV-Notification)
	if len(d.data) < 1 {
		return nil, fmt.Errorf("insufficient data for COV notification")
	}

	apduType := d.data[0]
	if apduType != COVNotificationUnconfirmed && apduType != COVNotificationConfirmed {
		return nil, fmt.Errorf("invalid COV notification APDU type: 0x%02x", apduType)
	}

	d.pos = 1

	// For confirmed notifications, skip invoke ID
	if apduType == COVNotificationConfirmed {
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("insufficient data for confirmed COV notification")
		}
		d.pos++ // Skip invoke ID
	}

	// Decode process ID
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for process ID")
	}
	notification.ProcessID = binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
	d.pos += 4

	// Decode initiating device
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for initiating device")
	}
	notification.InitiatingDevice = binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
	d.pos += 4

	// Decode monitored object
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for monitored object")
	}
	notification.MonitoredObject = binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
	d.pos += 4

	// Decode time remaining
	if d.pos+4 > len(d.data) {
		return nil, fmt.Errorf("insufficient data for time remaining")
	}
	notification.TimeRemaining = binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
	d.pos += 4

	// Decode list of values
	for d.pos < len(d.data) {
		propertyID, value, err := d.decodePropertyValue()
		if err != nil {
			return nil, fmt.Errorf("failed to decode property value: %v", err)
		}
		if propertyID != 0 {
			notification.ListOfValues[propertyID] = value
		}
	}

	return notification, nil
}

// decodePropertyValue decodes a property ID and its value
func (d *COVNotificationDecoder) decodePropertyValue() (uint32, interface{}, error) {
	if d.pos >= len(d.data) {
		return 0, nil, nil
	}

	// Look for property ID tag (0x4e)
	if d.data[d.pos] == 0x4e {
		d.pos++ // Skip opening tag

		// Read property ID
		if d.pos >= len(d.data) {
			return 0, nil, fmt.Errorf("insufficient data for property ID")
		}
		propertyID := uint32(d.data[d.pos])
		d.pos++

		// Decode value
		value, err := d.decodeValue()
		if err != nil {
			return 0, nil, err
		}

		// Skip closing tag if present
		if d.pos < len(d.data) && d.data[d.pos] == 0x4f {
			d.pos++
		}

		return propertyID, value, nil
	}

	// If no property ID tag found, try to decode as direct value
	value, err := d.decodeValue()
	return 0, value, err
}

// decodeValue decodes different BACnet value types
func (d *COVNotificationDecoder) decodeValue() (interface{}, error) {
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("insufficient data for value")
	}

	tag := d.data[d.pos]
	d.pos++

	switch tag {
	case 0x21: // Unsigned integer
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for unsigned integer")
		}
		value := binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
		d.pos += 4
		return value, nil

	case 0x22: // Signed integer
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for signed integer")
		}
		value := int32(binary.BigEndian.Uint32(d.data[d.pos : d.pos+4]))
		d.pos += 4
		return value, nil

	case 0x44: // Real (float)
		if d.pos+4 > len(d.data) {
			return nil, fmt.Errorf("insufficient data for real")
		}
		value := binary.BigEndian.Uint32(d.data[d.pos : d.pos+4])
		d.pos += 4
		return value, nil

	case 0x91: // Boolean
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("insufficient data for boolean")
		}
		value := d.data[d.pos] != 0
		d.pos++
		return value, nil

	case 0x4e: // Character string
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("insufficient data for string length")
		}
		length := int(d.data[d.pos])
		d.pos++
		if d.pos+length > len(d.data) {
			return nil, fmt.Errorf("insufficient data for string")
		}
		value := string(d.data[d.pos : d.pos+length])
		d.pos += length
		return value, nil

	default:
		return nil, fmt.Errorf("unsupported value type: 0x%02x", tag)
	}
}

// ParseCOVNotification parses a COV notification from raw APDU data
func ParseCOVNotification(apduData []byte) (*COVNotification, error) {
	decoder := NewCOVNotificationDecoder(apduData)
	return decoder.DecodeCOVNotification()
}

// String returns a human-readable representation of the COV notification
func (c *COVNotification) String() string {
	result := fmt.Sprintf("COV Notification:\n")
	result += fmt.Sprintf("  Process ID: %d\n", c.ProcessID)
	result += fmt.Sprintf("  Initiating Device: %d\n", c.InitiatingDevice)
	result += fmt.Sprintf("  Monitored Object: %d\n", c.MonitoredObject)
	result += fmt.Sprintf("  Time Remaining: %d seconds\n", c.TimeRemaining)
	result += fmt.Sprintf("  Values:\n")

	for propID, value := range c.ListOfValues {
		result += fmt.Sprintf("    Property %d: %v\n", propID, value)
	}

	return result
}
