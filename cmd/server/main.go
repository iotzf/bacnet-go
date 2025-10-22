package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iotzf/bacnet/internal/bacnet"
)

func main() {
	var (
		deviceID      = flag.Uint("device", 123, "Device ID")
		deviceName    = flag.String("name", "BACnet Go Server", "Device name")
		port          = flag.Int("port", 47808, "BACnet port")
		interfaceName = flag.String("interface", "", "Network interface name")
		scenario      = flag.String("scenario", "office", "Simulation scenario: office, warehouse, home, factory")
		verbose       = flag.Bool("verbose", false, "Enable verbose logging")
		configFile    = flag.String("config", "", "Configuration file path")
	)
	flag.Parse()

	// Set up logging
	if *verbose {
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	}

	fmt.Printf("BACnet Go Server\n")
	fmt.Printf("================\n")
	fmt.Printf("Device ID: %d\n", *deviceID)
	fmt.Printf("Device Name: %s\n", *deviceName)
	fmt.Printf("Port: %d\n", *port)
	fmt.Printf("Scenario: %s\n", *scenario)
	fmt.Printf("Verbose: %t\n", *verbose)
	fmt.Println()

	// Create BACnet server
	server := bacnet.NewBACnetServer(uint32(*deviceID), *deviceName, *port, *interfaceName)

	// Create device manager
	deviceManager := bacnet.NewDeviceManager()

	// Create object factory
	factory := &bacnet.ObjectFactory{}

	// Add device object
	deviceObj := factory.CreateDeviceObject(uint32(*deviceID), *deviceName)
	deviceManager.AddObject(deviceObj)

	// Add sample objects
	deviceManager.AddObject(factory.CreateAnalogInputObject(1001, "Temperature Sensor", 25.5))
	deviceManager.AddObject(factory.CreateAnalogOutputObject(2001, "Heater Control", 0.0))
	deviceManager.AddObject(factory.CreateBinaryInputObject(3001, "Door Sensor", false))
	deviceManager.AddObject(factory.CreateBinaryOutputObject(4001, "Light Control", false))
	deviceManager.AddObject(factory.CreateFileObject(5001, "Config File", []byte("Sample configuration file content")))

	// Update object list
	objectListManager := bacnet.NewObjectListManager(deviceManager)
	objectListManager.UpdateObjectList(uint32(*deviceID))

	// Create device simulator
	simulator := bacnet.NewDeviceSimulator(server, deviceManager)

	// Create scenario simulator
	scenarioSimulator := bacnet.NewScenarioSimulator(simulator)

	// Create performance monitor
	performanceMonitor := bacnet.NewPerformanceMonitor()

	// Create data logger
	dataLogger := bacnet.NewDataLogger()

	// Start server
	fmt.Println("Starting BACnet server...")
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Start simulator
	fmt.Println("Starting device simulator...")
	if err := simulator.Start(); err != nil {
		log.Fatalf("Failed to start simulator: %v", err)
	}

	// Run scenario
	fmt.Printf("Running %s scenario...\n", *scenario)
	scenarioSimulator.RunScenario(*scenario)

	fmt.Println("BACnet server is running. Press Ctrl+C to stop.")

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
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan

	fmt.Println("\nShutting down BACnet server...")

	// Stop simulator
	if err := simulator.Stop(); err != nil {
		log.Printf("Error stopping simulator: %v", err)
	}

	// Stop server
	if err := server.Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}

	// Print final statistics
	fmt.Println("\nFinal Statistics:")
	stats := performanceMonitor.GetStatistics()
	for key, value := range stats {
		fmt.Printf("  %s: %v\n", key, value)
	}

	// Print data statistics
	fmt.Println("\nData Statistics:")
	tempStats := dataLogger.GetStatistics(1001)
	if tempStats != nil {
		for key, value := range tempStats {
			fmt.Printf("  Temperature %s: %v\n", key, value)
		}
	}

	fmt.Println("BACnet server stopped.")
}
