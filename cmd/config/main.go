package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/iotzf/bacnet/internal/bacnet"
)

// ServerConfig represents the server configuration
type ServerConfig struct {
	DeviceID   uint32         `json:"device_id"`
	DeviceName string         `json:"device_name"`
	Port       int            `json:"port"`
	Interface  string         `json:"interface"`
	Scenario   string         `json:"scenario"`
	Verbose    bool           `json:"verbose"`
	Objects    []ObjectConfig `json:"objects"`
}

// ObjectConfig represents an object configuration
type ObjectConfig struct {
	ObjectID     uint32                 `json:"object_id"`
	ObjectType   uint16                 `json:"object_type"`
	Name         string                 `json:"name"`
	Properties   map[string]interface{} `json:"properties"`
	COVEnabled   bool                   `json:"cov_enabled"`
	COVThreshold float32                `json:"cov_threshold"`
	ReadOnly     bool                   `json:"read_only"`
}

func main() {
	var (
		action     = flag.String("action", "create", "Action: create, validate, convert")
		configFile = flag.String("config", "server.json", "Configuration file path")
		deviceID   = flag.Uint("device", 123, "Device ID")
		deviceName = flag.String("name", "BACnet Go Server", "Device name")
		port       = flag.Int("port", 47808, "BACnet port")
		scenario   = flag.String("scenario", "office", "Simulation scenario")
	)
	flag.Parse()

	switch *action {
	case "create":
		createConfig(*configFile, *deviceID, *deviceName, *port, *scenario)
	case "validate":
		validateConfig(*configFile)
	case "convert":
		convertConfig(*configFile)
	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}

// createConfig creates a new configuration file
func createConfig(configFile string, deviceID uint32, deviceName string, port int, scenario string) {
	config := ServerConfig{
		DeviceID:   deviceID,
		DeviceName: deviceName,
		Port:       port,
		Interface:  "",
		Scenario:   scenario,
		Verbose:    false,
		Objects: []ObjectConfig{
			{
				ObjectID:   deviceID,
				ObjectType: bacnet.ObjectTypeDevice,
				Name:       deviceName,
				Properties: map[string]interface{}{
					"object_name":       deviceName,
					"object_type":       bacnet.ObjectTypeDevice,
					"device_type":       0,
					"firmware_revision": "1.0.0",
					"vendor_name":       "BACnet Go Server",
					"vendor_identifier": 0x1234,
					"model_name":        "BACnet Go Device",
					"description":       "BACnet Go implementation server",
				},
				COVEnabled:   false,
				COVThreshold: 0.0,
				ReadOnly:     true,
			},
			{
				ObjectID:   1001,
				ObjectType: bacnet.ObjectTypeAnalogInput,
				Name:       "Temperature Sensor",
				Properties: map[string]interface{}{
					"object_name":   "Temperature Sensor",
					"object_type":   bacnet.ObjectTypeAnalogInput,
					"present_value": 25.5,
					"description":   "Temperature Sensor 1001",
					"units":         62, // Degrees Celsius
					"status_flags":  0,
					"reliability":   0,
				},
				COVEnabled:   true,
				COVThreshold: 0.1,
				ReadOnly:     false,
			},
			{
				ObjectID:   2001,
				ObjectType: bacnet.ObjectTypeAnalogOutput,
				Name:       "Heater Control",
				Properties: map[string]interface{}{
					"object_name":   "Heater Control",
					"object_type":   bacnet.ObjectTypeAnalogOutput,
					"present_value": 0.0,
					"description":   "Heater Control 2001",
					"units":         62, // Degrees Celsius
					"status_flags":  0,
					"reliability":   0,
				},
				COVEnabled:   true,
				COVThreshold: 0.1,
				ReadOnly:     false,
			},
			{
				ObjectID:   3001,
				ObjectType: bacnet.ObjectTypeBinaryInput,
				Name:       "Door Sensor",
				Properties: map[string]interface{}{
					"object_name":   "Door Sensor",
					"object_type":   bacnet.ObjectTypeBinaryInput,
					"present_value": false,
					"description":   "Door Sensor 3001",
					"status_flags":  0,
					"reliability":   0,
				},
				COVEnabled:   true,
				COVThreshold: 0.0,
				ReadOnly:     false,
			},
			{
				ObjectID:   4001,
				ObjectType: bacnet.ObjectTypeBinaryOutput,
				Name:       "Light Control",
				Properties: map[string]interface{}{
					"object_name":   "Light Control",
					"object_type":   bacnet.ObjectTypeBinaryOutput,
					"present_value": false,
					"description":   "Light Control 4001",
					"status_flags":  0,
					"reliability":   0,
				},
				COVEnabled:   true,
				COVThreshold: 0.0,
				ReadOnly:     false,
			},
			{
				ObjectID:   5001,
				ObjectType: bacnet.ObjectTypeFile,
				Name:       "Config File",
				Properties: map[string]interface{}{
					"object_name":        "Config File",
					"object_type":        bacnet.ObjectTypeFile,
					"file_size":          0,
					"file_access_method": bacnet.FileAccessStream,
					"description":        "Config File 5001",
					"status_flags":       0,
					"reliability":        0,
				},
				COVEnabled:   false,
				COVThreshold: 0.0,
				ReadOnly:     false,
			},
		},
	}

	// Write configuration to file
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal config: %v", err)
	}

	if err := os.WriteFile(configFile, data, 0644); err != nil {
		log.Fatalf("Failed to write config file: %v", err)
	}

	fmt.Printf("Configuration file created: %s\n", configFile)
}

// validateConfig validates a configuration file
func validateConfig(configFile string) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var config ServerConfig
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}

	// Validate configuration
	errors := make([]string, 0)

	// Validate device ID
	if config.DeviceID == 0 {
		errors = append(errors, "Device ID cannot be 0")
	}

	// Validate device name
	if config.DeviceName == "" {
		errors = append(errors, "Device name cannot be empty")
	}

	// Validate port
	if config.Port < 1 || config.Port > 65535 {
		errors = append(errors, "Port must be between 1 and 65535")
	}

	// Validate scenario
	validScenarios := []string{"office", "warehouse", "home", "factory"}
	validScenario := false
	for _, s := range validScenarios {
		if config.Scenario == s {
			validScenario = true
			break
		}
	}
	if !validScenario {
		errors = append(errors, fmt.Sprintf("Invalid scenario: %s (must be one of: %v)", config.Scenario, validScenarios))
	}

	// Validate objects
	objectIDs := make(map[uint32]bool)
	for i, obj := range config.Objects {
		// Check for duplicate object IDs
		if objectIDs[obj.ObjectID] {
			errors = append(errors, fmt.Sprintf("Duplicate object ID %d at index %d", obj.ObjectID, i))
		}
		objectIDs[obj.ObjectID] = true

		// Validate object ID
		if obj.ObjectID == 0 {
			errors = append(errors, fmt.Sprintf("Object ID cannot be 0 at index %d", i))
		}

		// Validate object type
		if obj.ObjectType > 127 {
			errors = append(errors, fmt.Sprintf("Object type %d is invalid at index %d (must be <= 127)", obj.ObjectType, i))
		}

		// Validate object name
		if obj.Name == "" {
			errors = append(errors, fmt.Sprintf("Object name cannot be empty at index %d", i))
		}

		// Validate COV threshold
		if obj.COVThreshold < 0 {
			errors = append(errors, fmt.Sprintf("COV threshold cannot be negative at index %d", i))
		}
	}

	if len(errors) > 0 {
		fmt.Println("Configuration validation failed:")
		for _, err := range errors {
			fmt.Printf("  - %s\n", err)
		}
		os.Exit(1)
	}

	fmt.Println("Configuration validation passed!")
	fmt.Printf("Device ID: %d\n", config.DeviceID)
	fmt.Printf("Device Name: %s\n", config.DeviceName)
	fmt.Printf("Port: %d\n", config.Port)
	fmt.Printf("Scenario: %s\n", config.Scenario)
	fmt.Printf("Objects: %d\n", len(config.Objects))
}

// convertConfig converts a configuration file to a different format
func convertConfig(configFile string) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var config ServerConfig
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}

	// Convert to YAML-like format
	fmt.Println("# BACnet Go Server Configuration")
	fmt.Printf("device_id: %d\n", config.DeviceID)
	fmt.Printf("device_name: \"%s\"\n", config.DeviceName)
	fmt.Printf("port: %d\n", config.Port)
	fmt.Printf("interface: \"%s\"\n", config.Interface)
	fmt.Printf("scenario: \"%s\"\n", config.Scenario)
	fmt.Printf("verbose: %t\n", config.Verbose)
	fmt.Println()
	fmt.Println("objects:")

	for i, obj := range config.Objects {
		fmt.Printf("  - index: %d\n", i)
		fmt.Printf("    object_id: %d\n", obj.ObjectID)
		fmt.Printf("    object_type: %d\n", obj.ObjectType)
		fmt.Printf("    name: \"%s\"\n", obj.Name)
		fmt.Printf("    cov_enabled: %t\n", obj.COVEnabled)
		fmt.Printf("    cov_threshold: %.2f\n", obj.COVThreshold)
		fmt.Printf("    read_only: %t\n", obj.ReadOnly)
		fmt.Printf("    properties:\n")

		for key, value := range obj.Properties {
			switch v := value.(type) {
			case string:
				fmt.Printf("      %s: \"%s\"\n", key, v)
			case float64:
				fmt.Printf("      %s: %.2f\n", key, v)
			case bool:
				fmt.Printf("      %s: %t\n", key, v)
			default:
				fmt.Printf("      %s: %v\n", key, v)
			}
		}
		fmt.Println()
	}
}
