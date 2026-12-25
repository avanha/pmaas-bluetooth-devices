// Package switchbot knows SwitchBot's Bluetooth devices that broadcast what they measure, so need no connection.
//
// A SwitchBot advertises under 0xFD3D (service data) and company ID 0x0969 (manufacturer data); see frame.go. Which device it is is
// the first byte of the service data, and the address is in the manufacturer data, so an address can be read off an
// advertisement that a phone's operating system hides it from.
//
// Another SwitchBot that broadcasts a reading is a value like OutdoorMeter: a kind byte, a name, and where its reading is. Add it
// to All, and to devices.All.
package switchbot

import "github.com/avanha/pmaas-spi/bluetooth"

// All is every model in the package.
func All() []bluetooth.DeviceModel {
	return []bluetooth.DeviceModel{OutdoorMeter}
}

// OutdoorThermometer names the outdoor meter (W3400010) at the address. It is recognized without this, as "SwitchBot Outdoor Meter"
// and the end of its address: this is for a name of your own. It panics if the address is not one.
func OutdoorThermometer(address string, name string) bluetooth.ConfiguredDevice {
	return bluetooth.ConfigureModel(OutdoorMeter, address, name)
}
