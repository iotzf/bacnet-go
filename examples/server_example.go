package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iotzf/bacnet/internal/bacnet"
)

func main() {
	fmt.Println("BACnet Go Server - Complete Example")
	fmt.Println("====================================")

	// Create configuration
	config := &bacnet.Config{
		DeviceID:   123,
		DeviceName: "BACnet Go Server",
		Port:       47808,
		Interface:  "",
		Scenario:   "office",
		Verbose:    true,
		LogLevel:   "info",
		LogFile:    "logs/server.log",
		Objects: []bacnet.ObjectConfig{
			{
				ObjectID:   123,
				ObjectType: bacnet.ObjectTypeDevice,
				Name:       "BACnet Go Server",
				Properties: map[string]interface{}{
					"object_name":       "BACnet Go Server",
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
		},
	}

	// Create logger
	logger, err := bacnet.NewLogger(bacnet.LogLevelInfo, config.LogFile)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	logger.Info("Starting BACnet Go Server")

	// Create BACnet server
	server := bacnet.NewBACnetServer(config.DeviceID, config.DeviceName, config.Port, config.Interface)

	// Create device manager
	deviceManager := bacnet.NewDeviceManager()

	// Create object factory
	factory := &bacnet.ObjectFactory{}

	// Add objects from configuration
	for _, objConfig := range config.Objects {
		var obj *bacnet.BACnetObject

		switch objConfig.ObjectType {
		case bacnet.ObjectTypeDevice:
			obj = factory.CreateDeviceObject(objConfig.ObjectID, objConfig.Name)
		case bacnet.ObjectTypeAnalogInput:
			if val, ok := objConfig.Properties["present_value"].(float64); ok {
				obj = factory.CreateAnalogInputObject(objConfig.ObjectID, objConfig.Name, float32(val))
			} else {
				obj = factory.CreateAnalogInputObject(objConfig.ObjectID, objConfig.Name, 0.0)
			}
		case bacnet.ObjectTypeAnalogOutput:
			if val, ok := objConfig.Properties["present_value"].(float64); ok {
				obj = factory.CreateAnalogOutputObject(objConfig.ObjectID, objConfig.Name, float32(val))
			} else {
				obj = factory.CreateAnalogOutputObject(objConfig.ObjectID, objConfig.Name, 0.0)
			}
		case bacnet.ObjectTypeBinaryInput:
			if val, ok := objConfig.Properties["present_value"].(bool); ok {
				obj = factory.CreateBinaryInputObject(objConfig.ObjectID, objConfig.Name, val)
			} else {
				obj = factory.CreateBinaryInputObject(objConfig.ObjectID, objConfig.Name, false)
			}
		case bacnet.ObjectTypeBinaryOutput:
			if val, ok := objConfig.Properties["present_value"].(bool); ok {
				obj = factory.CreateBinaryOutputObject(objConfig.ObjectID, objConfig.Name, val)
			} else {
				obj = factory.CreateBinaryOutputObject(objConfig.ObjectID, objConfig.Name, false)
			}
		default:
			obj = bacnet.NewBACnetObject(objConfig.ObjectID, objConfig.ObjectType)
			obj.SetProperty(bacnet.PropObjectName, objConfig.Name)
		}

		// Set additional properties
		for key, value := range objConfig.Properties {
			// Convert property name to ID
			var propID uint32
			switch key {
			case "object_name":
				propID = bacnet.PropObjectName
			case "object_type":
				propID = bacnet.PropObjectType
			case "present_value":
				propID = bacnet.PropPresentValue
			case "description":
				propID = bacnet.PropDescription
			case "units":
				propID = bacnet.PropUnits
			case "status_flags":
				propID = bacnet.PropStatusFlags
			case "reliability":
				propID = bacnet.PropReliability
			case "device_type":
				propID = bacnet.PropDeviceType
			case "firmware_revision":
				propID = bacnet.PropFirmwareRevision
			case "vendor_name":
				propID = bacnet.PropVendorName
			case "vendor_identifier":
				propID = bacnet.PropVendorIdentifier
			case "model_name":
				propID = bacnet.PropModelName
			default:
				continue
			}

			obj.SetProperty(propID, value)
		}

		// Set COV settings
		obj.COVEnabled = objConfig.COVEnabled
		obj.COVThreshold = objConfig.COVThreshold
		obj.ReadOnly = objConfig.ReadOnly

		deviceManager.AddObject(obj)
	}

	// Update object list
	objectListManager := bacnet.NewObjectListManager(deviceManager)
	objectListManager.UpdateObjectList(config.DeviceID)

	// Create device simulator
	simulator := bacnet.NewDeviceSimulator(server, deviceManager)

	// Create scenario simulator
	scenarioSimulator := bacnet.NewScenarioSimulator(simulator)

	// Create performance monitor
	performanceMonitor := bacnet.NewPerformanceMonitor()

	// Create data logger
	dataLogger := bacnet.NewDataLogger()

	// Create metrics collector
	metricsCollector := bacnet.NewMetricsCollector()

	// Create health checker
	healthChecker := bacnet.NewHealthChecker()

	// Add health checks
	healthChecker.AddCheck("server", func() error {
		if !server.running {
			return fmt.Errorf("server is not running")
		}
		return nil
	})

	healthChecker.AddCheck("simulator", func() error {
		if !simulator.running {
			return fmt.Errorf("simulator is not running")
		}
		return nil
	})

	// Start server
	logger.Info("Starting BACnet server...")
	if err := server.Start(); err != nil {
		logger.Error("Failed to start server: %v", err)
		return
	}

	// Start simulator
	logger.Info("Starting device simulator...")
	if err := simulator.Start(); err != nil {
		logger.Error("Failed to start simulator: %v", err)
		return
	}

	// Run scenario
	logger.Info("Running %s scenario...", config.Scenario)
	scenarioSimulator.RunScenario(config.Scenario)

	logger.Info("BACnet server is running. Press Ctrl+C to stop.")

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start performance monitoring
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				performanceMonitor.LogStatistics()

				// Update metrics
				stats := performanceMonitor.GetStatistics()
				for key, value := range stats {
					metricsCollector.SetMetric(key, value)
				}

				// Check health
				if !healthChecker.IsHealthy() {
					logger.Warn("Health check failed")
				}
			}
		}
	}()

	// Start data logging
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Log temperature data
				if obj, exists := deviceManager.GetObject(1001); exists {
					if temp, exists := obj.GetProperty(bacnet.PropPresentValue); exists {
						dataLogger.LogData(1001, temp)
					}
				}

				// Log door sensor data
				if obj, exists := deviceManager.GetObject(3001); exists {
					if door, exists := obj.GetProperty(bacnet.PropPresentValue); exists {
						dataLogger.LogData(3001, door)
					}
				}
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan

	logger.Info("Shutting down BACnet server...")

	// Stop simulator
	if err := simulator.Stop(); err != nil {
		logger.Error("Error stopping simulator: %v", err)
	}

	// Stop server
	if err := server.Stop(); err != nil {
		logger.Error("Error stopping server: %v", err)
	}

	// Print final statistics
	logger.Info("Final Statistics:")
	stats := performanceMonitor.GetStatistics()
	for key, value := range stats {
		logger.Info("  %s: %v", key, value)
	}

	// Print data statistics
	logger.Info("Data Statistics:")
	tempStats := dataLogger.GetStatistics(1001)
	if tempStats != nil {
		for key, value := range tempStats {
			logger.Info("  Temperature %s: %v", key, value)
		}
	}

	// Print metrics
	logger.Info("Metrics:")
	metrics := metricsCollector.GetMetrics()
	for key, value := range metrics {
		logger.Info("  %s: %v", key, value)
	}

	logger.Info("BACnet server stopped.")
}
