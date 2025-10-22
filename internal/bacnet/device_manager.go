package bacnet

import (
	"encoding/binary"
	"fmt"
	"sync"
)

// DeviceManager manages BACnet objects and their properties
type DeviceManager struct {
	objects map[uint32]*BACnetObject
	mutex   sync.RWMutex
}

// NewDeviceManager creates a new device manager
func NewDeviceManager() *DeviceManager {
	return &DeviceManager{
		objects: make(map[uint32]*BACnetObject),
	}
}

// AddObject adds a new BACnet object
func (dm *DeviceManager) AddObject(obj *BACnetObject) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()
	dm.objects[obj.ObjectID] = obj
}

// GetObject returns an object by ID
func (dm *DeviceManager) GetObject(objectID uint32) (*BACnetObject, bool) {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()
	obj, exists := dm.objects[objectID]
	return obj, exists
}

// GetObjectList returns all object IDs
func (dm *DeviceManager) GetObjectList() []uint32 {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	objects := make([]uint32, 0, len(dm.objects))
	for objectID := range dm.objects {
		objects = append(objects, objectID)
	}
	return objects
}

// RemoveObject removes an object by ID
func (dm *DeviceManager) RemoveObject(objectID uint32) bool {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	_, exists := dm.objects[objectID]
	if exists {
		delete(dm.objects, objectID)
	}
	return exists
}

// GetProperty returns a property value for an object
func (dm *DeviceManager) GetProperty(objectID uint32, propertyID uint32) (interface{}, error) {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	obj, exists := dm.objects[objectID]
	if !exists {
		return nil, fmt.Errorf("object %d not found", objectID)
	}

	obj.mutex.RLock()
	defer obj.mutex.RUnlock()

	value, exists := obj.Properties[propertyID]
	if !exists {
		return nil, fmt.Errorf("property %d not found in object %d", propertyID, objectID)
	}

	return value, nil
}

// SetProperty sets a property value for an object
func (dm *DeviceManager) SetProperty(objectID uint32, propertyID uint32, value interface{}) error {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	obj, exists := dm.objects[objectID]
	if !exists {
		return fmt.Errorf("object %d not found", objectID)
	}

	obj.mutex.Lock()
	defer obj.mutex.Unlock()

	obj.Properties[propertyID] = value
	return nil
}

// GetObjectType returns the object type for an object
func (dm *DeviceManager) GetObjectType(objectID uint32) (uint16, error) {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	obj, exists := dm.objects[objectID]
	if !exists {
		return 0, fmt.Errorf("object %d not found", objectID)
	}

	return obj.ObjectType, nil
}

// IsCOVEnabled checks if COV is enabled for an object
func (dm *DeviceManager) IsCOVEnabled(objectID uint32) bool {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	obj, exists := dm.objects[objectID]
	if !exists {
		return false
	}

	return obj.COVEnabled
}

// GetCOVThreshold returns the COV threshold for an object
func (dm *DeviceManager) GetCOVThreshold(objectID uint32) float32 {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	obj, exists := dm.objects[objectID]
	if !exists {
		return 0
	}

	return obj.COVThreshold
}

// ObjectProperty represents a property with metadata
type ObjectProperty struct {
	PropertyID uint32
	Value      interface{}
	ReadOnly   bool
	Required   bool
}

// BACnetObject represents a BACnet object with enhanced functionality
type BACnetObject struct {
	ObjectID     uint32
	ObjectType   uint16
	Properties   map[uint32]interface{}
	COVEnabled   bool
	COVThreshold float32
	ReadOnly     bool
	mutex        sync.RWMutex
}

// NewBACnetObject creates a new BACnet object
func NewBACnetObject(objectID uint32, objectType uint16) *BACnetObject {
	return &BACnetObject{
		ObjectID:   objectID,
		ObjectType: objectType,
		Properties: make(map[uint32]interface{}),
		COVEnabled: false,
		ReadOnly:   false,
	}
}

// SetProperty sets a property value
func (obj *BACnetObject) SetProperty(propertyID uint32, value interface{}) {
	obj.mutex.Lock()
	defer obj.mutex.Unlock()
	obj.Properties[propertyID] = value
}

// GetProperty gets a property value
func (obj *BACnetObject) GetProperty(propertyID uint32) (interface{}, bool) {
	obj.mutex.RLock()
	defer obj.mutex.RUnlock()
	value, exists := obj.Properties[propertyID]
	return value, exists
}

// HasProperty checks if a property exists
func (obj *BACnetObject) HasProperty(propertyID uint32) bool {
	obj.mutex.RLock()
	defer obj.mutex.RUnlock()
	_, exists := obj.Properties[propertyID]
	return exists
}

// GetPropertyList returns all property IDs
func (obj *BACnetObject) GetPropertyList() []uint32 {
	obj.mutex.RLock()
	defer obj.mutex.RUnlock()

	properties := make([]uint32, 0, len(obj.Properties))
	for propertyID := range obj.Properties {
		properties = append(properties, propertyID)
	}
	return properties
}

// Clone creates a copy of the object
func (obj *BACnetObject) Clone() *BACnetObject {
	obj.mutex.RLock()
	defer obj.mutex.RUnlock()

	newObj := &BACnetObject{
		ObjectID:     obj.ObjectID,
		ObjectType:   obj.ObjectType,
		Properties:   make(map[uint32]interface{}),
		COVEnabled:   obj.COVEnabled,
		COVThreshold: obj.COVThreshold,
		ReadOnly:     obj.ReadOnly,
	}

	for k, v := range obj.Properties {
		newObj.Properties[k] = v
	}

	return newObj
}

// ObjectFactory creates BACnet objects based on type
type ObjectFactory struct{}

// CreateDeviceObject creates a device object
func (of *ObjectFactory) CreateDeviceObject(deviceID uint32, deviceName string) *BACnetObject {
	obj := NewBACnetObject(deviceID, ObjectTypeDevice)
	obj.SetProperty(PropObjectName, deviceName)
	obj.SetProperty(PropObjectType, ObjectTypeDevice)
	obj.SetProperty(PropDeviceType, uint32(0))
	obj.SetProperty(PropFirmwareRevision, "1.0.0")
	obj.SetProperty(PropVendorName, "BACnet Go Server")
	obj.SetProperty(PropVendorIdentifier, uint32(0x1234))
	obj.SetProperty(PropModelName, "BACnet Go Device")
	obj.SetProperty(PropDescription, "BACnet Go implementation server")
	obj.SetProperty(PropObjectList, []uint32{}) // Will be populated later
	return obj
}

// CreateAnalogInputObject creates an analog input object
func (of *ObjectFactory) CreateAnalogInputObject(objectID uint32, name string, value float32) *BACnetObject {
	obj := NewBACnetObject(objectID, ObjectTypeAnalogInput)
	obj.SetProperty(PropObjectName, name)
	obj.SetProperty(PropObjectType, ObjectTypeAnalogInput)
	obj.SetProperty(PropPresentValue, value)
	obj.SetProperty(PropDescription, fmt.Sprintf("Analog Input %d", objectID))
	obj.SetProperty(PropUnits, uint32(62)) // Degrees Celsius
	obj.SetProperty(PropStatusFlags, uint32(0))
	obj.SetProperty(PropReliability, uint32(0)) // No Fault Detected
	obj.COVEnabled = true
	obj.COVThreshold = 0.1
	return obj
}

// CreateAnalogOutputObject creates an analog output object
func (of *ObjectFactory) CreateAnalogOutputObject(objectID uint32, name string, value float32) *BACnetObject {
	obj := NewBACnetObject(objectID, ObjectTypeAnalogOutput)
	obj.SetProperty(PropObjectName, name)
	obj.SetProperty(PropObjectType, ObjectTypeAnalogOutput)
	obj.SetProperty(PropPresentValue, value)
	obj.SetProperty(PropDescription, fmt.Sprintf("Analog Output %d", objectID))
	obj.SetProperty(PropUnits, uint32(62)) // Degrees Celsius
	obj.SetProperty(PropStatusFlags, uint32(0))
	obj.SetProperty(PropReliability, uint32(0)) // No Fault Detected
	obj.COVEnabled = true
	obj.COVThreshold = 0.1
	return obj
}

// CreateBinaryInputObject creates a binary input object
func (of *ObjectFactory) CreateBinaryInputObject(objectID uint32, name string, value bool) *BACnetObject {
	obj := NewBACnetObject(objectID, ObjectTypeBinaryInput)
	obj.SetProperty(PropObjectName, name)
	obj.SetProperty(PropObjectType, ObjectTypeBinaryInput)
	obj.SetProperty(PropPresentValue, value)
	obj.SetProperty(PropDescription, fmt.Sprintf("Binary Input %d", objectID))
	obj.SetProperty(PropStatusFlags, uint32(0))
	obj.SetProperty(PropReliability, uint32(0)) // No Fault Detected
	obj.COVEnabled = true
	return obj
}

// CreateBinaryOutputObject creates a binary output object
func (of *ObjectFactory) CreateBinaryOutputObject(objectID uint32, name string, value bool) *BACnetObject {
	obj := NewBACnetObject(objectID, ObjectTypeBinaryOutput)
	obj.SetProperty(PropObjectName, name)
	obj.SetProperty(PropObjectType, ObjectTypeBinaryOutput)
	obj.SetProperty(PropPresentValue, value)
	obj.SetProperty(PropDescription, fmt.Sprintf("Binary Output %d", objectID))
	obj.SetProperty(PropStatusFlags, uint32(0))
	obj.SetProperty(PropReliability, uint32(0)) // No Fault Detected
	obj.COVEnabled = true
	return obj
}

// CreateFileObject creates a file object
func (of *ObjectFactory) CreateFileObject(objectID uint32, name string, content []byte) *BACnetObject {
	obj := NewBACnetObject(objectID, ObjectTypeFile)
	obj.SetProperty(PropObjectName, name)
	obj.SetProperty(PropObjectType, ObjectTypeFile)
	obj.SetProperty(PropFileSize, uint32(len(content)))
	obj.SetProperty(PropFileAccessMethod, uint32(FileAccessStream))
	obj.SetProperty(PropDescription, fmt.Sprintf("File %d", objectID))
	obj.SetProperty(PropStatusFlags, uint32(0))
	obj.SetProperty(PropReliability, uint32(0)) // No Fault Detected
	obj.ReadOnly = false
	return obj
}

// PropertyValidator validates property values
type PropertyValidator struct{}

// ValidateProperty validates a property value based on its type and ID
func (pv *PropertyValidator) ValidateProperty(propertyID uint32, value interface{}) error {
	switch propertyID {
	case PropObjectName:
		if str, ok := value.(string); !ok || len(str) == 0 {
			return fmt.Errorf("ObjectName must be a non-empty string")
		}
	case PropPresentValue:
		// Present value validation depends on object type
		// This is a simplified validation
		switch v := value.(type) {
		case float32, float64, int, int32, int64, uint32, uint64, bool:
			// Valid types
		default:
			return fmt.Errorf("PresentValue must be a numeric or boolean value")
		}
	case PropObjectType:
		if objType, ok := value.(uint16); !ok {
			return fmt.Errorf("ObjectType must be a uint16")
		} else if objType > 127 {
			return fmt.Errorf("ObjectType must be <= 127")
		}
	case PropDeviceType:
		if _, ok := value.(uint32); !ok {
			return fmt.Errorf("DeviceType must be a uint32")
		}
	case PropUnits:
		if _, ok := value.(uint32); !ok {
			return fmt.Errorf("Units must be a uint32")
		}
	case PropStatusFlags:
		if flags, ok := value.(uint32); !ok {
			return fmt.Errorf("StatusFlags must be a uint32")
		} else if flags > 0x0F {
			return fmt.Errorf("StatusFlags must be <= 0x0F")
		}
	case PropReliability:
		if reliability, ok := value.(uint32); !ok {
			return fmt.Errorf("Reliability must be a uint32")
		} else if reliability > 15 {
			return fmt.Errorf("Reliability must be <= 15")
		}
	default:
		// For unknown properties, accept any value
	}

	return nil
}

// ObjectListManager manages object lists
type ObjectListManager struct {
	deviceManager *DeviceManager
}

// NewObjectListManager creates a new object list manager
func NewObjectListManager(deviceManager *DeviceManager) *ObjectListManager {
	return &ObjectListManager{
		deviceManager: deviceManager,
	}
}

// UpdateObjectList updates the object list property of the device
func (olm *ObjectListManager) UpdateObjectList(deviceID uint32) error {
	objectList := olm.deviceManager.GetObjectList()
	return olm.deviceManager.SetProperty(deviceID, PropObjectList, objectList)
}

// GetObjectListProperty returns the object list as a property value
func (olm *ObjectListManager) GetObjectListProperty(deviceID uint32) ([]uint32, error) {
	value, err := olm.deviceManager.GetProperty(deviceID, PropObjectList)
	if err != nil {
		return nil, err
	}

	if objectList, ok := value.([]uint32); ok {
		return objectList, nil
	}

	return nil, fmt.Errorf("ObjectList property is not a []uint32")
}

// AddObjectToList adds an object to the device's object list
func (olm *ObjectListManager) AddObjectToList(deviceID uint32, objectID uint32) error {
	objectList, err := olm.GetObjectListProperty(deviceID)
	if err != nil {
		return err
	}

	// Check if object already exists
	for _, id := range objectList {
		if id == objectID {
			return nil // Already exists
		}
	}

	objectList = append(objectList, objectID)
	return olm.deviceManager.SetProperty(deviceID, PropObjectList, objectList)
}

// RemoveObjectFromList removes an object from the device's object list
func (olm *ObjectListManager) RemoveObjectFromList(deviceID uint32, objectID uint32) error {
	objectList, err := olm.GetObjectListProperty(deviceID)
	if err != nil {
		return err
	}

	// Find and remove the object
	for i, id := range objectList {
		if id == objectID {
			objectList = append(objectList[:i], objectList[i+1:]...)
			return olm.deviceManager.SetProperty(deviceID, PropObjectList, objectList)
		}
	}

	return fmt.Errorf("Object %d not found in object list", objectID)
}
