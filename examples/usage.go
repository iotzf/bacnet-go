package main

import (
	"fmt"

	"github.com/iotzf/bacnet/internal/bacnet"
)

func main() {
	fmt.Println("BACnet Go 服务示例")
	fmt.Println("==================")

	// 1. 对象访问服务示例
	fmt.Println("\n1. 对象访问服务 (Object Access Services)")
	fmt.Println("----------------------------------------")

	// ReadProperty 示例
	readFrame := bacnet.BuildReadPropertyAPDU(123, bacnet.ObjectTypeDevice, bacnet.PropObjectName)
	fmt.Printf("ReadProperty APDU: %x\n", readFrame)

	// WriteProperty 示例
	writeFrame := bacnet.BuildWritePropertyAPDU(456, bacnet.ObjectTypeAnalogOutput, bacnet.PropPresentValue, float32(75.5))
	fmt.Printf("WriteProperty APDU: %x\n", writeFrame)

	// 2. 控制服务示例
	fmt.Println("\n2. 控制服务 (Control Services)")
	fmt.Println("-----------------------------")

	// DeviceCommunicationControl 示例
	controlFrame := bacnet.BuildDeviceCommunicationControlAPDU(789, false, bacnet.DurationInfinite)
	fmt.Printf("DeviceCommunicationControl APDU: %x\n", controlFrame)

	// ReinitializeDevice 示例
	reinitFrame := bacnet.BuildReinitializeDeviceAPDU(789, bacnet.ReinitColdStart, "admin123")
	fmt.Printf("ReinitializeDevice APDU: %x\n", reinitFrame)

	// 3. 报警与事件服务示例
	fmt.Println("\n3. 报警与事件服务 (Alarm and Event Services)")
	fmt.Println("------------------------------------------")

	// SubscribeCOV 示例
	covFrame := bacnet.BuildSubscribeCOVAPDU(789, 123, bacnet.ObjectTypeAnalogInput, 0xffff, true)
	fmt.Printf("SubscribeCOV APDU: %x\n", covFrame)

	// UnsubscribeCOV 示例
	uncovFrame := bacnet.BuildUnsubscribeCOVAPDU(789, 123, bacnet.ObjectTypeAnalogInput)
	fmt.Printf("UnsubscribeCOV APDU: %x\n", uncovFrame)

	// 4. 文件访问服务示例
	fmt.Println("\n4. 文件访问服务 (File Access Services)")
	fmt.Println("------------------------------------")

	// AtomicReadFile 示例
	readFileFrame := bacnet.BuildAtomicReadFileStreamAPDU(789, 456, bacnet.ObjectTypeFile, 0, 100)
	fmt.Printf("AtomicReadFile APDU: %x\n", readFileFrame)

	// AtomicWriteFile 示例
	writeData := []byte("Hello BACnet File Access!")
	writeFileFrame := bacnet.BuildAtomicWriteFileStreamAPDU(789, 456, bacnet.ObjectTypeFile, 0, writeData)
	fmt.Printf("AtomicWriteFile APDU: %x\n", writeFileFrame)

	// 5. 完整帧构建示例
	fmt.Println("\n5. 完整帧构建示例")
	fmt.Println("----------------")

	// Who-Is 完整帧
	whoisFrame := bacnet.BuildWhoIsFrame()
	fmt.Printf("Who-Is 完整帧: %x\n", whoisFrame)

	// ReadProperty 完整帧
	npdu := bacnet.BuildNPDU()
	readAPDU := bacnet.BuildReadPropertyAPDU(123, bacnet.ObjectTypeDevice, bacnet.PropObjectName)
	payload := append(npdu, readAPDU...)
	bvlc := bacnet.BuildBVLC(bacnet.BVLCFuncOriginalBroadcastNPDU, len(payload))
	readFrame = append(bvlc, payload...)
	fmt.Printf("ReadProperty 完整帧: %x\n", readFrame)

	fmt.Println("\n所有服务实现完成！")
	fmt.Println("使用 cmd/bacnet/main.go 进行实际通信测试")
}
