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
		timeout       = flag.Duration("timeout", 5*time.Second, "Request timeout")
		multiple      = flag.Bool("multiple", false, "Read multiple common properties")
	)
	flag.Parse()

	if *interfaceName == "" {
		log.Fatal("Please specify network interface with -interface flag")
	}

	if *deviceID == 0 || *objectID == 0 {
		log.Fatal("Device ID and Object ID are required for read service")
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

	fmt.Printf("ReadProperty Tool started on interface %s\n", *interfaceName)
	fmt.Printf("Target: Device %d, Object %d (Type: %s)\n", *deviceID, *objectID, bacnet.GetObjectTypeName(uint16(*objectType)))

	// Define properties to read
	properties := []uint32{uint32(*propertyID)}
	if *multiple {
		properties = []uint32{
			bacnet.PropObjectName,       // 77
			bacnet.PropObjectType,       // 75
			bacnet.PropPresentValue,     // 85
			bacnet.PropDescription,      // 28
			bacnet.PropDeviceType,       // 74
			bacnet.PropFirmwareRevision, // 44
			bacnet.PropVendorName,       // 121
			bacnet.PropModelName,        // 70
		}
	}

	// Send ReadProperty requests for each property
	for i, propID := range properties {
		fmt.Printf("\n=== Reading Property %d: %s ===\n", propID, bacnet.GetPropertyName(propID))

		// Build ReadProperty request
		apdu := bacnet.BuildReadPropertyAPDU(uint32(*objectID), uint16(*objectType), propID)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame := append(bvlc, payload...)

		fmt.Printf("Sending ReadProperty request (%d bytes): %x\n", len(frame), frame)

		// Send request
		_, err = conn.WriteToUDP(frame, broadcastAddr)
		if err != nil {
			log.Printf("Failed to send ReadProperty request: %v", err)
			continue
		}

		// Listen for response
		conn.SetReadDeadline(time.Now().Add(*timeout))
		buffer := make([]byte, 1024)

		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Printf("Timeout waiting for response to property %d\n", propID)
			} else {
				log.Printf("Read error: %v", err)
			}
			continue
		}

		fmt.Printf("Received %d bytes from %s\n", n, addr)
		fmt.Printf("Raw response: %x\n", buffer[:n])

		// Parse ReadProperty response
		if n > 8 { // Minimum size for BACnet frame
			// Skip BVLC header (4 bytes) and NPDU (2 bytes)
			apduStart := 6
			if apduStart < n {
				apduData := buffer[apduStart:n]
				fmt.Printf("APDU data: %x\n", apduData)

				// Check if this is a ReadProperty response
				if len(apduData) > 0 && apduData[0] == 0x30 { // Complex ACK
					response, err := bacnet.ParseReadPropertyResponse(apduData)
					if err != nil {
						fmt.Printf("Failed to parse ReadProperty response: %v\n", err)
					} else {
						fmt.Printf("=== Parsed Response ===\n")
						fmt.Print(response.String())
						fmt.Println("======================")

						// Display formatted value
						if response.ErrorClass == 0 && response.ErrorCode == 0 {
							fmt.Printf("Formatted Value: %s\n", formatPropertyValue(response.PropertyValue, propID))
						}
					}
				} else {
					fmt.Printf("Not a ReadProperty response (APDU type: 0x%02x)\n", apduData[0])
				}
			}
		}

		// Add delay between requests to avoid overwhelming the device
		if i < len(properties)-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	fmt.Println("\nReadProperty operations completed!")
}

// formatPropertyValue formats property values for better readability
func formatPropertyValue(value interface{}, propertyID uint32) string {
	switch v := value.(type) {
	case string:
		return fmt.Sprintf("\"%s\"", v)
	case uint32:
		switch propertyID {
		case bacnet.PropObjectType:
			return fmt.Sprintf("%d (%s)", v, bacnet.GetObjectTypeName(uint16(v)))
		case bacnet.PropDeviceType:
			return fmt.Sprintf("%d", v)
		default:
			return fmt.Sprintf("%d", v)
		}
	case int32:
		return fmt.Sprintf("%d", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case uint32: // Real value (stored as uint32)
		if propertyID == bacnet.PropPresentValue {
			// Convert to float for Present Value
			return fmt.Sprintf("%.2f", float32(v))
		}
		return fmt.Sprintf("%d", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}
