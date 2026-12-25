package switchbot

import "github.com/avanha/pmaas-spi/bluetooth"

// What every SwitchBot advertises, whatever it is.
//
// Service data under the 16-bit UUID 0xFD3D, from which the kind of device and its battery are read:
//
//	[0]  the kind of device, in the low 7 bits ('w' = 0x77 is the outdoor meter). The top bit is a flag these models don't use.
//	[1]  status bits, which differ by device
//	[2]  the battery percentage, in the low 7 bits
//
// Manufacturer data under company ID 0x0969 (Woan Technology), without the ID:
//
//	[0:6]  the device's own address, in the order it is written. Nothing is printed on the unit, and macOS does not give an
//	       application a device's address, so this is where to read it from
//	[6]    a counter that changes when the device takes a new measurement (it stayed the same across seven repeats of one frame),
//	       so each measurement is a payload of its own to the sources' coalescing, and its repeats are not
//	[7]    status bits
//	[8:]   what the device reports, which is specific to it
//
// A device's advertisement can carry the service data, the manufacturer data, or both, and a source can deliver them in different
// advertisements. So a model reads what is there and says nothing about what isn't.
const (
	// companyID is Woan Technology's, which SwitchBot is a brand of.
	companyID = 0x0969

	// serviceUUIDShort is the 16-bit UUID the service data is under.
	serviceUUIDShort = 0xfd3d

	// kindMask is the part of the first service data byte that says what the device is.
	kindMask = 0x7f

	// batteryMask is the part of the third service data byte that is the percentage.
	batteryMask = 0x7f

	// reportedAt is where what a device reports starts in the manufacturer data.
	reportedAt = 8
)

// serviceUUID is serviceUUIDShort in the 128-bit form the fields use.
var serviceUUID = bluetooth.UUID16(serviceUUIDShort)

// kindOf is what a device's service data says it is, or false if there is no such data.
func kindOf(service []byte) (byte, bool) {
	if len(service) < 1 {
		return 0, false
	}

	return service[0] & kindMask, true
}

// batteryOf is the battery percentage in a device's service data, or nil if it has none or says something that can't be right.
func batteryOf(service []byte) *int {
	if len(service) < 3 {
		return nil
	}

	level := int(service[2] & batteryMask)
	if level > 100 {
		return nil
	}

	return bluetooth.Percent(level)
}

// reportedBy is what a device reports in its manufacturer data, which is the part after its address, the counter and the status
// bits, or nil if there isn't that much.
func reportedBy(manufacturer []byte) []byte {
	if len(manufacturer) <= reportedAt {
		return nil
	}

	return manufacturer[reportedAt:]
}

// temperatureAndHumidity reads the three bytes SwitchBot's thermometers use for a reading:
//
//	[0]  the low 4 bits are the tenths of a degree
//	[1]  the low 7 bits are the whole degrees; the top bit is SET for a temperature at or above zero (the opposite of what is
//	     usual), and clear for one below it
//	[2]  the low 7 bits are the humidity percentage
//
// It reports false for a reading that can't be one: a tenth over 9, or a humidity over 100.
func temperatureAndHumidity(b [3]byte) (bluetooth.Environment, bool) {
	tenths := int(b[0] & 0x0f)
	degrees := int(b[1] & 0x7f)
	humidity := int(b[2] & 0x7f)

	if tenths > 9 || humidity > 100 {
		return bluetooth.Environment{}, false
	}

	total := degrees*10 + tenths
	if b[1]&0x80 == 0 {
		total = -total
	}

	return bluetooth.Environment{
		Temperature: float32(total) / float32(10),
		Humidity:    float32(humidity),
		HasHumidity: true,
	}, true
}
