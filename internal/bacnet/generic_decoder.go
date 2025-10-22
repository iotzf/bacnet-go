package bacnet

import (
	"fmt"
)

// BACnetResponse represents a generic BACnet response
type BACnetResponse struct {
	ResponseType string      // 响应类型
	Data         interface{} // 响应数据
	RawData      []byte      // 原始数据
}

// ResponseType constants
const (
	ResponseTypeReadProperty    = "ReadProperty"
	ResponseTypeWriteProperty   = "WriteProperty"
	ResponseTypeControlService  = "ControlService"
	ResponseTypeFileAccess      = "FileAccess"
	ResponseTypeCOVNotification = "COVNotification"
	ResponseTypeSimpleACK       = "SimpleACK"
	ResponseTypeComplexACK      = "ComplexACK"
	ResponseTypeError           = "Error"
	ResponseTypeUnknown         = "Unknown"
)

// BACnetResponseDecoder provides generic response decoding capabilities
type BACnetResponseDecoder struct {
	data []byte
}

// NewBACnetResponseDecoder creates a new generic response decoder
func NewBACnetResponseDecoder(data []byte) *BACnetResponseDecoder {
	return &BACnetResponseDecoder{
		data: data,
	}
}

// DecodeResponse automatically detects and decodes BACnet responses
func (d *BACnetResponseDecoder) DecodeResponse() (*BACnetResponse, error) {
	if len(d.data) < 1 {
		return nil, fmt.Errorf("insufficient data for response")
	}

	apduType := d.data[0]

	switch apduType {
	case 0x10: // Unconfirmed-Request
		return d.decodeUnconfirmedRequest()
	case 0x20: // Simple ACK
		return d.decodeSimpleACK()
	case 0x30: // Complex ACK
		return d.decodeComplexACK()
	case 0x50: // Error
		return d.decodeError()
	default:
		return &BACnetResponse{
			ResponseType: ResponseTypeUnknown,
			Data:         fmt.Sprintf("Unknown APDU type: 0x%02x", apduType),
			RawData:      d.data,
		}, nil
	}
}

// decodeUnconfirmedRequest decodes unconfirmed requests (like COV notifications)
func (d *BACnetResponseDecoder) decodeUnconfirmedRequest() (*BACnetResponse, error) {
	if len(d.data) < 2 {
		return nil, fmt.Errorf("insufficient data for unconfirmed request")
	}

	serviceChoice := d.data[1]

	switch serviceChoice {
	case COVNotificationUnconfirmed:
		notification, err := ParseCOVNotification(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse COV notification: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeCOVNotification,
			Data:         notification,
			RawData:      d.data,
		}, nil
	case COVNotificationConfirmed:
		notification, err := ParseCOVNotification(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse COV notification: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeCOVNotification,
			Data:         notification,
			RawData:      d.data,
		}, nil
	default:
		return &BACnetResponse{
			ResponseType: ResponseTypeUnknown,
			Data:         fmt.Sprintf("Unknown unconfirmed service: 0x%02x", serviceChoice),
			RawData:      d.data,
		}, nil
	}
}

// decodeSimpleACK decodes simple ACK responses
func (d *BACnetResponseDecoder) decodeSimpleACK() (*BACnetResponse, error) {
	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for simple ACK")
	}

	invokeID := d.data[1]
	serviceChoice := d.data[2]

	return &BACnetResponse{
		ResponseType: ResponseTypeSimpleACK,
		Data: map[string]interface{}{
			"InvokeID":      invokeID,
			"ServiceChoice": serviceChoice,
			"ServiceName":   getServiceName(serviceChoice),
		},
		RawData: d.data,
	}, nil
}

// decodeComplexACK decodes complex ACK responses
func (d *BACnetResponseDecoder) decodeComplexACK() (*BACnetResponse, error) {
	if len(d.data) < 3 {
		return nil, fmt.Errorf("insufficient data for complex ACK")
	}

	invokeID := d.data[1]
	serviceChoice := d.data[2]

	switch serviceChoice {
	case ServiceReadProperty:
		response, err := ParseReadPropertyResponse(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse ReadProperty response: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeReadProperty,
			Data:         response,
			RawData:      d.data,
		}, nil

	case ServiceWriteProperty:
		response, err := ParseWritePropertyResponse(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse WriteProperty response: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeWriteProperty,
			Data:         response,
			RawData:      d.data,
		}, nil

	case ServiceDeviceCommunicationControl,
		ServiceConfirmedPrivateTransfer,
		ServiceConfirmedTextMessage,
		ServiceReinitializeDevice:
		response, err := ParseControlServiceResponse(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse control service response: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeControlService,
			Data:         response,
			RawData:      d.data,
		}, nil

	case ServiceAtomicReadFile,
		ServiceAtomicWriteFile:
		response, err := ParseFileAccessResponse(d.data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse file access response: %v", err)
		}
		return &BACnetResponse{
			ResponseType: ResponseTypeFileAccess,
			Data:         response,
			RawData:      d.data,
		}, nil

	default:
		return &BACnetResponse{
			ResponseType: ResponseTypeComplexACK,
			Data: map[string]interface{}{
				"InvokeID":      invokeID,
				"ServiceChoice": serviceChoice,
				"ServiceName":   getServiceName(serviceChoice),
			},
			RawData: d.data,
		}, nil
	}
}

// decodeError decodes error responses
func (d *BACnetResponseDecoder) decodeError() (*BACnetResponse, error) {
	if len(d.data) < 5 {
		return nil, fmt.Errorf("insufficient data for error response")
	}

	invokeID := d.data[1]
	serviceChoice := d.data[2]
	errorClass := d.data[3]
	errorCode := d.data[4]

	return &BACnetResponse{
		ResponseType: ResponseTypeError,
		Data: map[string]interface{}{
			"InvokeID":      invokeID,
			"ServiceChoice": serviceChoice,
			"ServiceName":   getServiceName(serviceChoice),
			"ErrorClass":    errorClass,
			"ErrorCode":     errorCode,
			"ErrorMessage":  getErrorMessage(errorClass, errorCode),
		},
		RawData: d.data,
	}, nil
}

// ParseBACnetResponse parses any BACnet response from raw APDU data
func ParseBACnetResponse(apduData []byte) (*BACnetResponse, error) {
	decoder := NewBACnetResponseDecoder(apduData)
	return decoder.DecodeResponse()
}

// String returns a human-readable representation of the BACnet response
func (b *BACnetResponse) String() string {
	result := fmt.Sprintf("BACnet Response:\n")
	result += fmt.Sprintf("  Type: %s\n", b.ResponseType)

	switch data := b.Data.(type) {
	case *ReadPropertyResponse:
		result += data.String()
	case *WritePropertyResponse:
		result += data.String()
	case *ControlServiceResponse:
		result += data.String()
	case *FileAccessResponse:
		result += data.String()
	case *COVNotification:
		result += data.String()
	case map[string]interface{}:
		for key, value := range data {
			result += fmt.Sprintf("  %s: %v\n", key, value)
		}
	case string:
		result += fmt.Sprintf("  Data: %s\n", data)
	default:
		result += fmt.Sprintf("  Data: %v\n", data)
	}

	result += fmt.Sprintf("  Raw Data: %x\n", b.RawData)
	return result
}

// getServiceName returns the name of a service choice
func getServiceName(serviceChoice uint8) string {
	switch serviceChoice {
	case ServiceReadProperty:
		return "ReadProperty"
	case ServiceWriteProperty:
		return "WriteProperty"
	case ServiceDeviceCommunicationControl:
		return "DeviceCommunicationControl"
	case ServiceConfirmedPrivateTransfer:
		return "ConfirmedPrivateTransfer"
	case ServiceConfirmedTextMessage:
		return "ConfirmedTextMessage"
	case ServiceReinitializeDevice:
		return "ReinitializeDevice"
	case ServiceSubscribeCOV:
		return "SubscribeCOV"
	case ServiceUnsubscribeCOV:
		return "UnsubscribeCOV"
	case ServiceAcknowledgeAlarm:
		return "AcknowledgeAlarm"
	case ServiceGetAlarmSummary:
		return "GetAlarmSummary"
	case ServiceGetEnrollmentSummary:
		return "GetEnrollmentSummary"
	case ServiceAtomicReadFile:
		return "AtomicReadFile"
	case ServiceAtomicWriteFile:
		return "AtomicWriteFile"
	case UnconfirmedWhoIs:
		return "Who-Is"
	default:
		return fmt.Sprintf("Unknown Service %d", serviceChoice)
	}
}
