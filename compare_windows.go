package ipxl

import "tinygo.org/x/bluetooth"

var ZeroCharacteristic = bluetooth.DeviceCharacteristic{}
var ZeroDevice = bluetooth.Device{}

func IsCharacteristicZero(char bluetooth.DeviceCharacteristic) bool {
	return char.String() == ZeroCharacteristic.String()
}

func IsDeviceZero(dev bluetooth.Device) bool {
	return dev.Address == ZeroDevice.Address
}
