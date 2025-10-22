package bacnet

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

// DeviceSimulator simulates BACnet device behavior
type DeviceSimulator struct {
	server        *BACnetServer
	deviceManager *DeviceManager
	running       bool
	stopChan      chan bool
	mutex         sync.RWMutex
	logger        *log.Logger
}

// NewDeviceSimulator creates a new device simulator
func NewDeviceSimulator(server *BACnetServer, deviceManager *DeviceManager) *DeviceSimulator {
	return &DeviceSimulator{
		server:        server,
		deviceManager: deviceManager,
		stopChan:      make(chan bool),
		logger:        log.New(log.Writer(), fmt.Sprintf("[Simulator] "), log.LstdFlags),
	}
}

// Start starts the device simulator
func (ds *DeviceSimulator) Start() error {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()

	if ds.running {
		return fmt.Errorf("simulator is already running")
	}

	ds.running = true
	ds.logger.Printf("Device simulator started")

	// Start simulation tasks
	go ds.simulateTemperatureSensor()
	go ds.simulateDoorSensor()
	go ds.simulateLightControl()
	go ds.simulateHeaterControl()

	return nil
}

// Stop stops the device simulator
func (ds *DeviceSimulator) Stop() error {
	ds.mutex.Lock()
	defer ds.mutex.Unlock()

	if !ds.running {
		return fmt.Errorf("simulator is not running")
	}

	ds.running = false
	close(ds.stopChan)

	ds.logger.Printf("Device simulator stopped")
	return nil
}

// simulateTemperatureSensor simulates a temperature sensor
func (ds *DeviceSimulator) simulateTemperatureSensor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	temperature := float32(25.0)
	trend := float32(0.1)

	for {
		select {
		case <-ds.stopChan:
			return
		case <-ticker.C:
			// Simulate temperature changes
			temperature += trend + (rand.Float32()-0.5)*0.2

			// Add some randomness to trend
			if rand.Float32() < 0.1 {
				trend = (rand.Float32() - 0.5) * 0.2
			}

			// Keep temperature in reasonable range
			if temperature < 15.0 {
				temperature = 15.0
				trend = 0.1
			} else if temperature > 35.0 {
				temperature = 35.0
				trend = -0.1
			}

			// Update temperature sensor
			ds.updateAnalogInput(1001, temperature)
		}
	}
}

// simulateDoorSensor simulates a door sensor
func (ds *DeviceSimulator) simulateDoorSensor() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	doorOpen := false

	for {
		select {
		case <-ds.stopChan:
			return
		case <-ticker.C:
			// Randomly change door state
			if rand.Float32() < 0.3 {
				doorOpen = !doorOpen
				ds.updateBinaryInput(3001, doorOpen)
			}
		}
	}
}

// simulateLightControl simulates light control
func (ds *DeviceSimulator) simulateLightControl() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	lightOn := false

	for {
		select {
		case <-ds.stopChan:
			return
		case <-ticker.C:
			// Randomly change light state
			if rand.Float32() < 0.2 {
				lightOn = !lightOn
				ds.updateBinaryOutput(4001, lightOn)
			}
		}
	}
}

// simulateHeaterControl simulates heater control
func (ds *DeviceSimulator) simulateHeaterControl() {
	ticker := time.NewTicker(8 * time.Second)
	defer ticker.Stop()

	heaterLevel := float32(0.0)
	targetTemp := float32(22.0)

	for {
		select {
		case <-ds.stopChan:
			return
		case <-ticker.C:
			// Get current temperature
			if obj, exists := ds.deviceManager.GetObject(1001); exists {
				if temp, exists := obj.GetProperty(PropPresentValue); exists {
					if currentTemp, ok := temp.(float32); ok {
						// Simple PID-like control
						error := targetTemp - currentTemp
						heaterLevel = error * 2.0

						// Limit heater level
						if heaterLevel < 0.0 {
							heaterLevel = 0.0
						} else if heaterLevel > 100.0 {
							heaterLevel = 100.0
						}

						ds.updateAnalogOutput(2001, heaterLevel)
					}
				}
			}
		}
	}
}

// updateAnalogInput updates an analog input value
func (ds *DeviceSimulator) updateAnalogInput(objectID uint32, value float32) {
	obj, exists := ds.deviceManager.GetObject(objectID)
	if !exists {
		return
	}

	// Check if value changed significantly for COV
	oldValue, _ := obj.GetProperty(PropPresentValue)
	if oldValue != nil {
		if oldFloat, ok := oldValue.(float32); ok {
			if abs(oldFloat-value) < obj.COVThreshold {
				return // Change too small
			}
		}
	}

	// Update value
	obj.SetProperty(PropPresentValue, value)

	// Trigger COV notifications
	if obj.COVEnabled {
		ds.server.triggerCOVNotifications(objectID, obj.ObjectType, PropPresentValue, value)
	}

	ds.logger.Printf("Updated analog input %d: %.2f", objectID, value)
}

// updateAnalogOutput updates an analog output value
func (ds *DeviceSimulator) updateAnalogOutput(objectID uint32, value float32) {
	obj, exists := ds.deviceManager.GetObject(objectID)
	if !exists {
		return
	}

	// Check if value changed significantly for COV
	oldValue, _ := obj.GetProperty(PropPresentValue)
	if oldValue != nil {
		if oldFloat, ok := oldValue.(float32); ok {
			if abs(oldFloat-value) < obj.COVThreshold {
				return // Change too small
			}
		}
	}

	// Update value
	obj.SetProperty(PropPresentValue, value)

	// Trigger COV notifications
	if obj.COVEnabled {
		ds.server.triggerCOVNotifications(objectID, obj.ObjectType, PropPresentValue, value)
	}

	ds.logger.Printf("Updated analog output %d: %.2f", objectID, value)
}

// updateBinaryInput updates a binary input value
func (ds *DeviceSimulator) updateBinaryInput(objectID uint32, value bool) {
	obj, exists := ds.deviceManager.GetObject(objectID)
	if !exists {
		return
	}

	// Check if value changed
	oldValue, _ := obj.GetProperty(PropPresentValue)
	if oldValue == value {
		return // No change
	}

	// Update value
	obj.SetProperty(PropPresentValue, value)

	// Trigger COV notifications
	if obj.COVEnabled {
		ds.server.triggerCOVNotifications(objectID, obj.ObjectType, PropPresentValue, value)
	}

	ds.logger.Printf("Updated binary input %d: %t", objectID, value)
}

// updateBinaryOutput updates a binary output value
func (ds *DeviceSimulator) updateBinaryOutput(objectID uint32, value bool) {
	obj, exists := ds.deviceManager.GetObject(objectID)
	if !exists {
		return
	}

	// Check if value changed
	oldValue, _ := obj.GetProperty(PropPresentValue)
	if oldValue == value {
		return // No change
	}

	// Update value
	obj.SetProperty(PropPresentValue, value)

	// Trigger COV notifications
	if obj.COVEnabled {
		ds.server.triggerCOVNotifications(objectID, obj.ObjectType, PropPresentValue, value)
	}

	ds.logger.Printf("Updated binary output %d: %t", objectID, value)
}

// abs returns the absolute value of a float32
func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

// ScenarioSimulator simulates different scenarios
type ScenarioSimulator struct {
	simulator *DeviceSimulator
	logger    *log.Logger
}

// NewScenarioSimulator creates a new scenario simulator
func NewScenarioSimulator(simulator *DeviceSimulator) *ScenarioSimulator {
	return &ScenarioSimulator{
		simulator: simulator,
		logger:    log.New(log.Writer(), fmt.Sprintf("[Scenario] "), log.LstdFlags),
	}
}

// RunScenario runs a specific scenario
func (ss *ScenarioSimulator) RunScenario(scenario string) {
	switch scenario {
	case "office":
		ss.runOfficeScenario()
	case "warehouse":
		ss.runWarehouseScenario()
	case "home":
		ss.runHomeScenario()
	case "factory":
		ss.runFactoryScenario()
	default:
		ss.logger.Printf("Unknown scenario: %s", scenario)
	}
}

// runOfficeScenario simulates an office environment
func (ss *ScenarioSimulator) runOfficeScenario() {
	ss.logger.Printf("Running office scenario")

	// Office hours simulation
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				hour := time.Now().Hour()

				// Office hours: 8 AM to 6 PM
				if hour >= 8 && hour <= 18 {
					// Lights on during office hours
					ss.simulator.updateBinaryOutput(4001, true)

					// Temperature control during office hours
					targetTemp := float32(22.0)
					if hour >= 12 && hour <= 14 {
						targetTemp = 21.0 // Lunch break - slightly cooler
					}

					// Update heater control
					if obj, exists := ss.simulator.deviceManager.GetObject(2001); exists {
						obj.SetProperty(PropPresentValue, targetTemp)
					}
				} else {
					// Lights off after hours
					ss.simulator.updateBinaryOutput(4001, false)
				}
			}
		}
	}()
}

// runWarehouseScenario simulates a warehouse environment
func (ss *ScenarioSimulator) runWarehouseScenario() {
	ss.logger.Printf("Running warehouse scenario")

	// Warehouse operations simulation
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Random warehouse activity
				if rand.Float32() < 0.7 {
					// Door opening/closing
					ss.simulator.updateBinaryInput(3001, true)
					time.Sleep(2 * time.Second)
					ss.simulator.updateBinaryInput(3001, false)
				}
			}
		}
	}()
}

// runHomeScenario simulates a home environment
func (ss *ScenarioSimulator) runHomeScenario() {
	ss.logger.Printf("Running home scenario")

	// Home automation simulation
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				hour := time.Now().Hour()

				// Home automation based on time
				if hour >= 6 && hour <= 8 {
					// Morning routine
					ss.simulator.updateBinaryOutput(4001, true) // Lights on
				} else if hour >= 22 || hour <= 5 {
					// Night time
					ss.simulator.updateBinaryOutput(4001, false) // Lights off
				}
			}
		}
	}()
}

// runFactoryScenario simulates a factory environment
func (ss *ScenarioSimulator) runFactoryScenario() {
	ss.logger.Printf("Running factory scenario")

	// Factory operations simulation
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// Factory equipment simulation
				if rand.Float32() < 0.3 {
					// Equipment startup/shutdown
					ss.simulator.updateBinaryInput(3001, rand.Float32() < 0.5)
				}

				// Temperature variations due to equipment
				if rand.Float32() < 0.2 {
					tempVariation := (rand.Float32() - 0.5) * 5.0
					if obj, exists := ss.simulator.deviceManager.GetObject(1001); exists {
						if temp, exists := obj.GetProperty(PropPresentValue); exists {
							if currentTemp, ok := temp.(float32); ok {
								newTemp := currentTemp + tempVariation
								ss.simulator.updateAnalogInput(1001, newTemp)
							}
						}
					}
				}
			}
		}
	}()
}

// DataLogger logs device data for analysis
type DataLogger struct {
	logger *log.Logger
	data   map[uint32][]interface{}
	mutex  sync.RWMutex
}

// NewDataLogger creates a new data logger
func NewDataLogger() *DataLogger {
	return &DataLogger{
		logger: log.New(log.Writer(), fmt.Sprintf("[DataLogger] "), log.LstdFlags),
		data:   make(map[uint32][]interface{}),
	}
}

// LogData logs data for an object
func (dl *DataLogger) LogData(objectID uint32, value interface{}) {
	dl.mutex.Lock()
	defer dl.mutex.Unlock()

	if dl.data[objectID] == nil {
		dl.data[objectID] = make([]interface{}, 0)
	}

	dl.data[objectID] = append(dl.data[objectID], value)

	// Keep only last 1000 entries
	if len(dl.data[objectID]) > 1000 {
		dl.data[objectID] = dl.data[objectID][len(dl.data[objectID])-1000:]
	}
}

// GetData returns logged data for an object
func (dl *DataLogger) GetData(objectID uint32) []interface{} {
	dl.mutex.RLock()
	defer dl.mutex.RUnlock()

	return dl.data[objectID]
}

// GetStatistics returns statistics for an object
func (dl *DataLogger) GetStatistics(objectID uint32) map[string]interface{} {
	dl.mutex.RLock()
	defer dl.mutex.RUnlock()

	data := dl.data[objectID]
	if len(data) == 0 {
		return nil
	}

	stats := make(map[string]interface{})
	stats["count"] = len(data)
	stats["latest"] = data[len(data)-1]

	// Calculate statistics for numeric values
	if len(data) > 0 {
		if firstValue, ok := data[0].(float32); ok {
			min := firstValue
			max := firstValue
			sum := float32(0)

			for _, v := range data {
				if floatVal, ok := v.(float32); ok {
					if floatVal < min {
						min = floatVal
					}
					if floatVal > max {
						max = floatVal
					}
					sum += floatVal
				}
			}

			stats["min"] = min
			stats["max"] = max
			stats["average"] = sum / float32(len(data))
		}
	}

	return stats
}

// PerformanceMonitor monitors server performance
type PerformanceMonitor struct {
	requestCount  int64
	responseCount int64
	errorCount    int64
	covCount      int64
	startTime     time.Time
	mutex         sync.RWMutex
	logger        *log.Logger
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor() *PerformanceMonitor {
	return &PerformanceMonitor{
		startTime: time.Now(),
		logger:    log.New(log.Writer(), fmt.Sprintf("[Performance] "), log.LstdFlags),
	}
}

// IncrementRequestCount increments the request count
func (pm *PerformanceMonitor) IncrementRequestCount() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	pm.requestCount++
}

// IncrementResponseCount increments the response count
func (pm *PerformanceMonitor) IncrementResponseCount() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	pm.responseCount++
}

// IncrementErrorCount increments the error count
func (pm *PerformanceMonitor) IncrementErrorCount() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	pm.errorCount++
}

// IncrementCOVCount increments the COV count
func (pm *PerformanceMonitor) IncrementCOVCount() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	pm.covCount++
}

// GetStatistics returns performance statistics
func (pm *PerformanceMonitor) GetStatistics() map[string]interface{} {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()

	uptime := time.Since(pm.startTime)

	stats := map[string]interface{}{
		"uptime":         uptime.String(),
		"request_count":  pm.requestCount,
		"response_count": pm.responseCount,
		"error_count":    pm.errorCount,
		"cov_count":      pm.covCount,
	}

	if uptime.Seconds() > 0 {
		stats["requests_per_second"] = float64(pm.requestCount) / uptime.Seconds()
		stats["responses_per_second"] = float64(pm.responseCount) / uptime.Seconds()
		stats["errors_per_second"] = float64(pm.errorCount) / uptime.Seconds()
		stats["cov_per_second"] = float64(pm.covCount) / uptime.Seconds()
	}

	return stats
}

// LogStatistics logs current statistics
func (pm *PerformanceMonitor) LogStatistics() {
	stats := pm.GetStatistics()
	pm.logger.Printf("Performance statistics: %+v", stats)
}
