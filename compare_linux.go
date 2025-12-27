package ipxl

import "tinygo.org/x/bluetooth"

var ZeroCharacteristic = bluetooth.DeviceCharacteristic{}
var ZeroDevice = bluetooth.Device{}

func IsCharacteristicZero(char bluetooth.DeviceCharacteristic) bool {
	return char == ZeroCharacteristic
}

func IsDeviceZero(dev bluetooth.Device) bool {
	return dev == ZeroDevice
}
