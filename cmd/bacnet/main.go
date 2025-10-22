package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/iotzf/bacnet/internal/bacnet"
)

func main() {
	var (
		interfaceName = flag.String("interface", "", "Network interface name (e.g., eth0, wlan0)")
		port          = flag.Int("port", 47808, "BACnet port (default: 47808)")
		timeout       = flag.Duration("timeout", 5*time.Second, "Request timeout")
		deviceID      = flag.Uint("device", 0, "Target device ID")
		objectID      = flag.Uint("object", 0, "Target object ID")
		objectType    = flag.Uint("type", 8, "Object type (8=Device, 0=AnalogInput, 1=AnalogOutput)")
		propertyID    = flag.Uint("property", 77, "Property ID (77=ObjectName, 85=PresentValue)")
		value         = flag.String("value", "", "Value to write")
		service       = flag.String("service", "whois", "Service: whois, read, write, control, cov, cov-listen, file")
	)
	flag.Parse()

	if *interfaceName == "" {
		log.Fatal("Please specify network interface with -interface flag")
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

	// Build frame based on service
	var frame []byte
	switch *service {
	case "whois":
		frame = bacnet.BuildWhoIsFrame()
		fmt.Printf("Sending Who-Is broadcast...\n")

	case "read":
		if *deviceID == 0 || *objectID == 0 {
			log.Fatal("Device ID and Object ID are required for read service")
		}
		apdu := bacnet.BuildReadPropertyAPDU(uint32(*objectID), uint16(*objectType), uint32(*propertyID))
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending ReadProperty request...\n")

	case "write":
		if *deviceID == 0 || *objectID == 0 || *value == "" {
			log.Fatal("Device ID, Object ID, and value are required for write service")
		}
		var writeValue interface{} = *value
		if strings.Contains(*value, ".") {
			if f, err := strconv.ParseFloat(*value, 32); err == nil {
				writeValue = float32(f)
			}
		} else if i, err := strconv.ParseInt(*value, 10, 32); err == nil {
			writeValue = uint32(i)
		}
		apdu := bacnet.BuildWritePropertyAPDU(uint32(*objectID), uint16(*objectType), uint32(*propertyID), writeValue)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending WriteProperty request...\n")

	case "control":
		if *deviceID == 0 {
			log.Fatal("Device ID is required for control service")
		}
		apdu := bacnet.BuildDeviceCommunicationControlAPDU(uint32(*deviceID), false, 0xffff)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending DeviceCommunicationControl request...\n")

	case "cov":
		if *deviceID == 0 || *objectID == 0 {
			log.Fatal("Device ID and Object ID are required for COV service")
		}
		apdu := bacnet.BuildSubscribeCOVAPDU(uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0xffff, true)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending SubscribeCOV request...\n")

	case "cov-listen":
		if *deviceID == 0 || *objectID == 0 {
			log.Fatal("Device ID and Object ID are required for COV listening")
		}
		apdu := bacnet.BuildSubscribeCOVAPDU(uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0xffff, true)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending SubscribeCOV request and listening for notifications...\n")

	case "file":
		if *deviceID == 0 || *objectID == 0 {
			log.Fatal("Device ID and Object ID are required for file service")
		}
		apdu := bacnet.BuildAtomicReadFileStreamAPDU(uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0, 100)
		npdu := bacnet.BuildNPDU()
		payload := append(npdu, apdu...)
		bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
		frame = append(bvlc, payload...)
		fmt.Printf("Sending AtomicReadFile request...\n")

	default:
		log.Fatalf("Unknown service: %s. Available: whois, read, write, control, cov, file", *service)
	}

	fmt.Printf("Frame (%d bytes): %x\n", len(frame), frame)
	fmt.Printf("Sending to %s on interface %s\n", broadcastAddr, *interfaceName)

	// Send request
	_, err = conn.WriteToUDP(frame, broadcastAddr)
	if err != nil {
		log.Fatalf("Failed to send request: %v", err)
	}

	fmt.Printf("Request sent successfully!\n")

	// Listen for responses
	fmt.Printf("Listening for responses for %v...\n", *timeout)
	conn.SetReadDeadline(time.Now().Add(*timeout))

	buffer := make([]byte, 1024)
	responseCount := 0
	for {
		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Printf("Timeout reached, received %d responses\n", responseCount)
				break
			}
			log.Printf("Read error: %v", err)
			continue
		}

		responseCount++
		fmt.Printf("Response %d (%d bytes) from %s: %x\n", responseCount, n, addr, buffer[:n])

		// Parse all responses using generic decoder
		if n > 8 {
			apduStart := 6
			if apduStart < n {
				apduData := buffer[apduStart:n]

				response, err := bacnet.ParseBACnetResponse(apduData)
				if err != nil {
					fmt.Printf("Failed to parse response: %v\n", err)
				} else {
					fmt.Printf("=== %s ===\n", response.ResponseType)
					fmt.Print(response.String())
					fmt.Println("========================")

					// Additional formatting for specific response types
					switch response.ResponseType {
					case bacnet.ResponseTypeReadProperty:
						if readResp, ok := response.Data.(*bacnet.ReadPropertyResponse); ok {
							if readResp.ErrorClass == 0 && readResp.ErrorCode == 0 {
								fmt.Printf("Formatted Value: %s\n", formatPropertyValue(readResp.PropertyValue, readResp.PropertyID))
							}
						}
					case bacnet.ResponseTypeWriteProperty:
						if writeResp, ok := response.Data.(*bacnet.WritePropertyResponse); ok {
							if writeResp.ErrorClass == 0 && writeResp.ErrorCode == 0 {
								fmt.Printf("Write operation completed successfully\n")
							}
						}
					case bacnet.ResponseTypeControlService:
						if ctrlResp, ok := response.Data.(*bacnet.ControlServiceResponse); ok {
							if ctrlResp.ErrorClass == 0 && ctrlResp.ErrorCode == 0 {
								fmt.Printf("Control operation completed successfully\n")
							}
						}
					case bacnet.ResponseTypeFileAccess:
						if fileResp, ok := response.Data.(*bacnet.FileAccessResponse); ok {
							if fileResp.ErrorClass == 0 && fileResp.ErrorCode == 0 {
								fmt.Printf("File operation completed successfully\n")
								if len(fileResp.FileData) > 0 {
									fmt.Printf("Data length: %d bytes\n", len(fileResp.FileData))
								}
							}
						}
					case bacnet.ResponseTypeCOVNotification:
						fmt.Printf("Property value changed notification received\n")
					case bacnet.ResponseTypeSimpleACK:
						fmt.Printf("Operation acknowledged by device\n")
					case bacnet.ResponseTypeError:
						fmt.Printf("Error response received\n")
					}
				}
			}
		}
	}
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
