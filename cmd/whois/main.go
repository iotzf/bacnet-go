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
		timeout       = flag.Duration("timeout", 5*time.Second, "Broadcast timeout")
	)
	flag.Parse()

	if *interfaceName == "" {
		log.Fatal("Please specify network interface with -interface flag")
	}

	// Build Who-Is frame
	frame := bacnet.BuildWhoIsFrame()
	fmt.Printf("Sending Who-Is frame (%d bytes): %x\n", len(frame), frame)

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

	// Set broadcast option
	if err := conn.SetWriteBuffer(1024); err != nil {
		log.Printf("Warning: Failed to set write buffer: %v", err)
	}

	// Get broadcast address
	addrs, err := iface.Addrs()
	if err != nil {
		log.Fatalf("Failed to get interface addresses: %v", err)
	}

	var broadcastAddr *net.UDPAddr
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				// Calculate broadcast address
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

	fmt.Printf("Broadcasting to %s on interface %s\n", broadcastAddr, *interfaceName)

	// Send broadcast
	_, err = conn.WriteToUDP(frame, broadcastAddr)
	if err != nil {
		log.Fatalf("Failed to send broadcast: %v", err)
	}

	fmt.Println("Who-Is broadcast sent successfully!")

	// Listen for responses
	fmt.Printf("Listening for responses for %v...\n", *timeout)
	conn.SetReadDeadline(time.Now().Add(*timeout))

	buffer := make([]byte, 1024)
	for {
		n, addr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Println("Timeout reached, no more responses")
				break
			}
			log.Printf("Read error: %v", err)
			continue
		}

		fmt.Printf("Received %d bytes from %s: %x\n", n, addr, buffer[:n])
	}
}
