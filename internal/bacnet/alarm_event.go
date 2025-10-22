package bacnet

import (
	"encoding/binary"
)

// Alarm and Event Service Choices
const (
	ServiceSubscribeCOV         = 0x05
	ServiceUnsubscribeCOV       = 0x06
	ServiceAcknowledgeAlarm     = 0x00
	ServiceGetAlarmSummary      = 0x03
	ServiceGetEnrollmentSummary = 0x04
)

// COV Subscription Types
const (
	COVSubscribeLifetime = 0
	COVSubscribeDuration = 1
)

// BuildSubscribeCOVAPDU builds a SubscribeCOV request APDU
func BuildSubscribeCOVAPDU(deviceID uint32, objectID uint32, objectType uint16, lifetime uint32, issueConfirmedNotifications bool) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ObjectID(4) + Lifetime(4) + Confirmed(1)
	apdu := make([]byte, 15)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceSubscribeCOV

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[7:9], objectType)
	binary.BigEndian.PutUint16(apdu[9:11], uint16(objectID))

	// Lifetime
	binary.BigEndian.PutUint32(apdu[11:15], lifetime)

	// Issue confirmed notifications
	if issueConfirmedNotifications {
		apdu = append(apdu, 0x91, 0x01) // Boolean true
	} else {
		apdu = append(apdu, 0x91, 0x00) // Boolean false
	}

	return apdu
}

// BuildUnsubscribeCOVAPDU builds an UnsubscribeCOV request APDU
func BuildUnsubscribeCOVAPDU(deviceID uint32, objectID uint32, objectType uint16) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ObjectID(4)
	apdu := make([]byte, 11)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceUnsubscribeCOV

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[7:9], objectType)
	binary.BigEndian.PutUint16(apdu[9:11], uint16(objectID))

	return apdu
}

// BuildAcknowledgeAlarmAPDU builds an AcknowledgeAlarm request APDU
func BuildAcknowledgeAlarmAPDU(deviceID uint32, objectID uint32, objectType uint16, eventState uint8, ackSource string, eventTime string, ackTime string) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + ObjectID(4) + EventState(1) + AckSource + EventTime + AckTime
	apdu := make([]byte, 12)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceAcknowledgeAlarm

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Object ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[7:9], objectType)
	binary.BigEndian.PutUint16(apdu[9:11], uint16(objectID))

	// Event state
	apdu[11] = eventState

	// Add acknowledgment source
	if ackSource != "" {
		ackSourceBytes := encodePropertyValue(ackSource)
		apdu = append(apdu, ackSourceBytes...)
	}

	// Add event time
	if eventTime != "" {
		eventTimeBytes := encodePropertyValue(eventTime)
		apdu = append(apdu, eventTimeBytes...)
	}

	// Add acknowledgment time
	if ackTime != "" {
		ackTimeBytes := encodePropertyValue(ackTime)
		apdu = append(apdu, ackTimeBytes...)
	}

	return apdu
}

// BuildGetAlarmSummaryAPDU builds a GetAlarmSummary request APDU
func BuildGetAlarmSummaryAPDU(deviceID uint32) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4)
	apdu := make([]byte, 7)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceGetAlarmSummary

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	return apdu
}

// BuildGetEnrollmentSummaryAPDU builds a GetEnrollmentSummary request APDU
func BuildGetEnrollmentSummaryAPDU(deviceID uint32, enrollmentFilter []uint32) []byte {
	// APDU: PDUType(1) + InvokeID(1) + ServiceChoice(1) + DeviceID(4) + EnrollmentFilter
	apdu := make([]byte, 7)
	apdu[0] = 0x00 // Confirmed-Request
	apdu[1] = 0x01 // InvokeID
	apdu[2] = ServiceGetEnrollmentSummary

	// Device ID (4 bytes: type(2) + instance(2))
	binary.BigEndian.PutUint16(apdu[3:5], ObjectTypeDevice)
	binary.BigEndian.PutUint16(apdu[5:7], uint16(deviceID))

	// Add enrollment filter if provided
	if len(enrollmentFilter) > 0 {
		// Opening tag for array
		apdu = append(apdu, 0x4e)
		// Add each enrollment ID
		for _, id := range enrollmentFilter {
			idBytes := encodePropertyValue(id)
			apdu = append(apdu, idBytes...)
		}
		// Closing tag for array
		apdu = append(apdu, 0x4f)
	}

	return apdu
}

// Event States
const (
	EventStateNormal    = 0
	EventStateFault     = 1
	EventStateOffnormal = 2
	EventStateHighLimit = 3
	EventStateLowLimit  = 4
)

// COV Notifications
const (
	COVNotificationUnconfirmed = 0x02
	COVNotificationConfirmed   = 0x03
)
