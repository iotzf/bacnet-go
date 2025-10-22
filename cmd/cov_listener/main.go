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
		deviceID      = flag.Uint("device", 0, "Target device ID for COV subscription")
		objectID      = flag.Uint("object", 0, "Target object ID for COV subscription")
		objectType    = flag.Uint("type", 0, "Object type (0=AnalogInput, 1=AnalogOutput, 3=BinaryInput, 4=BinaryOutput)")
		timeout       = flag.Duration("timeout", 30*time.Second, "COV subscription timeout")
	)
	flag.Parse()

	if *interfaceName == "" {
		log.Fatal("Please specify network interface with -interface flag")
	}

	if *deviceID == 0 || *objectID == 0 {
		log.Fatal("Device ID and Object ID are required for COV subscription")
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

	fmt.Printf("COV Listener started on interface %s\n", *interfaceName)
	fmt.Printf("Subscribing to Device %d, Object %d (Type %d)\n", *deviceID, *objectID, *objectType)

	// Build and send SubscribeCOV request
	apdu := bacnet.BuildSubscribeCOVAPDU(uint32(*deviceID), uint32(*objectID), uint16(*objectType), 0xffff, true)
	npdu := bacnet.BuildNPDU()
	payload := append(npdu, apdu...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	frame := append(bvlc, payload...)

	fmt.Printf("Sending SubscribeCOV request (%d bytes): %x\n", len(frame), frame)

	// Send subscription request
	_, err = conn.WriteToUDP(frame, broadcastAddr)
	if err != nil {
		log.Fatalf("Failed to send COV subscription: %v", err)
	}

	fmt.Println("COV subscription sent successfully!")
	fmt.Printf("Listening for COV notifications for %v...\n", *timeout)
	fmt.Println("==========================================")

	// Set up response handling
	conn.SetReadDeadline(time.Now().Add(*timeout))
	buffer := make([]byte, 1024)
	notificationCount := 0

	for {
		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Printf("\nTimeout reached, received %d COV notifications\n", notificationCount)
				break
			}
			log.Printf("Read error: %v", err)
			continue
		}

		fmt.Printf("\nReceived %d bytes from %s\n", n, addr)
		fmt.Printf("Raw data: %x\n", buffer[:n])

		// Try to parse as COV notification
		if n > 8 { // Minimum size for BACnet frame
			// Skip BVLC header (4 bytes) and NPDU (2 bytes)
			apduStart := 6
			if apduStart < n {
				apduData := buffer[apduStart:n]
				fmt.Printf("APDU data: %x\n", apduData)

				// Check if this is a COV notification
				if len(apduData) > 0 && (apduData[0] == bacnet.COVNotificationUnconfirmed || apduData[0] == bacnet.COVNotificationConfirmed) {
					notification, err := bacnet.ParseCOVNotification(apduData)
					if err != nil {
						fmt.Printf("Failed to parse COV notification: %v\n", err)
					} else {
						notificationCount++
						fmt.Printf("=== COV Notification #%d ===\n", notificationCount)
						fmt.Print(notification.String())
						fmt.Println("================================")
					}
				} else {
					fmt.Printf("Not a COV notification (APDU type: 0x%02x)\n", apduData[0])
				}
			}
		}
	}

	if notificationCount == 0 {
		fmt.Println("\nNo COV notifications received.")
		fmt.Println("This could mean:")
		fmt.Println("1. The device doesn't support COV notifications")
		fmt.Println("2. The object doesn't have COV notifications enabled")
		fmt.Println("3. The object value hasn't changed during the subscription period")
		fmt.Println("4. Network connectivity issues")
	}
}
