package switchbot

import "github.com/avanha/pmaas-spi/bluetooth"

// OutdoorMeter is the SwitchBot Indoor/Outdoor Thermo-Hygrometer, model W3400010. Its kind byte is 'w' (0x77), and its reading is
// the first three bytes of what it reports (see frame.go).
//
// Checked against a unit: captured advertisements, a Govee beside it, and SwitchBot's own app, which agreed on humidity and, once the
// temperature was steady, on 14.5 degrees. A temperature below zero is decoded as documented for SwitchBot's thermometers and has
// not been seen from this one.
var OutdoorMeter bluetooth.DeviceModel = &thermometer{
	kind:  'w',
	name:  "SwitchBot W3400010",
	title: "SwitchBot Outdoor Meter",
	read: func(reported []byte) (bluetooth.Environment, bool) {
		if len(reported) < 3 {
			return bluetooth.Environment{}, false
		}

		return temperatureAndHumidity([3]byte{reported[0], reported[1], reported[2]})
	},
}
