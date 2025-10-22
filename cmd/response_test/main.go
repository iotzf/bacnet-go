package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/iotzf/bacnet/internal/bacnet"
)

func main() {
	var (
		interfaceName = flag.String("interface", "", "Network interface name (e.g., eth0, wlan0)")
		port          = flag.Int("port", 47808, "BACnet port (default: 47808)")
		deviceID      = flag.Uint("device", 0, "Target device ID")
		objectID      = flag.Uint("object", 0, "Target object ID")
		objectType    = flag.Uint("type", 8, "Object type (8=Device, 0=AnalogInput, 1=AnalogOutput)")
		propertyID    = flag.Uint("property", 77, "Property ID (77=ObjectName, 85=PresentValue)")
		value         = flag.String("value", "", "Value to write")
		timeout       = flag.Duration("timeout", 5*time.Second, "Request timeout")
		testType      = flag.String("test", "all", "Test type: all, read, write, control, file, cov")
	)
	flag.Parse()

	if *interfaceName == "" {
		log.Fatal("Please specify network interface with -interface flag")
	}

	if *deviceID == 0 {
		log.Fatal("Device ID is required")
	}

	// Get interface
	iface, err := net.InterfaceByName(*interfaceName)
	if err != nil {
		log.Fatalf("Failed to get interface %s: %v", *interfaceName, err)
	}

	// Create UDP connection
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: *port})
	if err != nil {
		log.Fatalf("Failed to create UDP connection: %v", err)
	}
	defer conn.Close()

	// Get broadcast address
	addrs, err := iface.Addrs()
	if err != nil {
		log.Fatalf("Failed to get interface addresses: %v", err)
	}

	var broadcastAddr *net.UDPAddr
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				ip := ipnet.IP.To4()
				mask := ipnet.Mask
				broadcast := make(net.IP, 4)
				for i := 0; i < 4; i++ {
					broadcast[i] = ip[i] | (mask[i] ^ 0xff)
				}
				broadcastAddr = &net.UDPAddr{IP: broadcast, Port: *port}
				break
			}
		}
	}

	if broadcastAddr == nil {
		log.Fatal("No suitable broadcast address found")
	}

	fmt.Printf("BACnet Response Test Tool started on interface %s\n", *interfaceName)
	fmt.Printf("Target Device: %d\n", *deviceID)
	fmt.Println("==========================================")

	// Define test cases
	testCases := []TestCase{}

	switch *testType {
	case "all":
		testCases = []TestCase{
			{"ReadProperty", testReadProperty, uint32(*deviceID), uint32(*objectID), uint16(*objectType), uint32(*propertyID), ""},
			{"WriteProperty", testWriteProperty, uint32(*deviceID), uint32(*objectID), uint16(*objectType), uint32(*propertyID), *value},
			{"DeviceCommunicationControl", testDeviceCommunicationControl, uint32(*deviceID), 0, 0, 0, ""},
			{"AtomicReadFile", testAtomicReadFile, uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0, ""},
			{"SubscribeCOV", testSubscribeCOV, uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0, ""},
		}
	case "read":
		testCases = []TestCase{
			{"ReadProperty", testReadProperty, uint32(*deviceID), uint32(*objectID), uint16(*objectType), uint32(*propertyID), ""},
		}
	case "write":
		testCases = []TestCase{
			{"WriteProperty", testWriteProperty, uint32(*deviceID), uint32(*objectID), uint16(*objectType), uint32(*propertyID), *value},
		}
	case "control":
		testCases = []TestCase{
			{"DeviceCommunicationControl", testDeviceCommunicationControl, uint32(*deviceID), 0, 0, 0, ""},
		}
	case "file":
		testCases = []TestCase{
			{"AtomicReadFile", testAtomicReadFile, uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0, ""},
		}
	case "cov":
		testCases = []TestCase{
			{"SubscribeCOV", testSubscribeCOV, uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0, ""},
		}
	default:
		log.Fatalf("Unknown test type: %s", *testType)
	}

	// Execute test cases
	for i, testCase := range testCases {
		fmt.Printf("\n=== Test %d: %s ===\n", i+1, testCase.Name)

		frame := testCase.TestFunc(testCase.DeviceID, testCase.ObjectID, testCase.ObjectType, testCase.PropertyID, testCase.Value)
		fmt.Printf("Sending %s request (%d bytes): %x\n", testCase.Name, len(frame), frame)

		// Send request
		_, err = conn.WriteToUDP(frame, broadcastAddr)
		if err != nil {
			log.Printf("Failed to send %s request: %v", testCase.Name, err)
			continue
		}

		// Listen for response
		conn.SetReadDeadline(time.Now().Add(*timeout))
		buffer := make([]byte, 1024)

		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Printf("Timeout waiting for %s response\n", testCase.Name)
			} else {
				log.Printf("Read error: %v", err)
			}
			continue
		}

		fmt.Printf("Received %d bytes from %s\n", n, addr)
		fmt.Printf("Raw response: %x\n", buffer[:n])

		// Parse response
		if n > 8 {
			apduStart := 6
			if apduStart < n {
				apduData := buffer[apduStart:n]
				fmt.Printf("APDU data: %x\n", apduData)

				response, err := bacnet.ParseBACnetResponse(apduData)
				if err != nil {
					fmt.Printf("Failed to parse response: %v\n", err)
				} else {
					fmt.Printf("=== Parsed Response ===\n")
					fmt.Print(response.String())
					fmt.Println("======================")
				}
			}
		}

		// Add delay between tests
		if i < len(testCases)-1 {
			time.Sleep(500 * time.Millisecond)
		}
	}

	fmt.Println("\nAll tests completed!")
}

// TestCase represents a test case
type TestCase struct {
	Name       string
	TestFunc   func(uint32, uint32, uint16, uint32, string) []byte
	DeviceID   uint32
	ObjectID   uint32
	ObjectType uint16
	PropertyID uint32
	Value      string
}

// Test functions for different services
func testReadProperty(deviceID, objectID uint32, objectType uint16, propertyID uint32, value string) []byte {
	apdu := bacnet.BuildReadPropertyAPDU(objectID, objectType, propertyID)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	return append(bvlc, payload...)
}

func testWriteProperty(deviceID, objectID uint32, objectType uint16, propertyID uint32, value string) []byte {
	if value == "" {
		value = "test_value"
	}
	apdu := bacnet.BuildWritePropertyAPDU(objectID, objectType, propertyID, value)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	return append(bvlc, payload...)
}

func testDeviceCommunicationControl(deviceID, objectID uint32, objectType uint16, propertyID uint32, value string) []byte {
	apdu := bacnet.BuildDeviceCommunicationControlAPDU(deviceID, false, 0xffff)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	return append(bvlc, payload...)
}

func testAtomicReadFile(deviceID, objectID uint32, objectType uint16, propertyID uint32, value string) []byte {
	apdu := bacnet.BuildAtomicReadFileStreamAPDU(deviceID, objectID, objectType, 0, 100)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	return append(bvlc, payload...)
}

func testSubscribeCOV(deviceID, objectID uint32, objectType uint16, propertyID uint32, value string) []byte {
	apdu := bacnet.BuildSubscribeCOVAPDU(deviceID, objectID, objectType, 0xffff, true)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	return append(bvlc, payload...)
}
