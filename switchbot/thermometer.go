package switchbot

import (
	"time"

	"github.com/avanha/pmaas-spi/bluetooth"
)

// thermometer is a SwitchBot thermometer: a kind of device that reports a temperature and humidity in its manufacturer data. What
// differs between them is the kind byte, the name, and where in the data the reading is, so a new one is a value of this, not a
// new type.
type thermometer struct {
	// kind is what the device's service data says it is (frame.go).
	kind byte

	// name is what the model is called, and is what the bluetooth plugin shows as its make and model: "SwitchBot W3400010".
	name string

	// title is what an unnamed device is called, before the address: "SwitchBot Outdoor Meter".
	title string

	// read is the reading in what the device reported (frame.go: reportedBy), or false if there isn't a good one.
	read func(reported []byte) (bluetooth.Environment, bool)
}

var _ bluetooth.DeviceModel = (*thermometer)(nil)
var _ bluetooth.DefaultNamer = (*thermometer)(nil)

func (m *thermometer) Name() string            { return m.name }
func (m *thermometer) Kind() bluetooth.Kind    { return bluetooth.KindThermometer }
func (m *thermometer) NeedsScanResponse() bool { return false }
func (m *thermometer) New() bluetooth.Device   { return m }

// DefaultName is the title and the end of the address: "SwitchBot Outdoor Meter 4544". The device advertises no name.
func (m *thermometer) DefaultName(address string) string {
	return m.title + " " + bluetooth.AddressSuffix(address)
}

// Rules ask for anything with SwitchBot's service data. That is every SwitchBot there is, including the neighbors', which Identify
// then sorts out; it is the narrowest thing a rule can say, since it can't look at the kind byte.
func (m *thermometer) Rules() []bluetooth.Rule {
	return []bluetooth.Rule{{Name: "switchbot-" + m.name, ServiceUUID: serviceUUID}}
}

// Identify is whether the service data says it is this kind. A service UUID is not enough: it is every SwitchBot's, and the
// bluetooth plugin keeps the service data for this.
func (m *thermometer) Identify(known bluetooth.Fields) bool {
	kind, ok := kindOf(known.ServiceData[serviceUUID])

	return ok && kind == m.kind
}

// Hear reads what the advertisement carries: the battery from the service data, the reading from the manufacturer data. Either
// can be missing, and then it says nothing about it. It keeps no state, so every device of the model is the model itself.
func (m *thermometer) Hear(a *bluetooth.AdvertisementEvent, _ time.Time) bluetooth.Result {
	var result bluetooth.Result

	if service, ok := a.ServiceData[serviceUUID]; ok {
		// Another kind of SwitchBot at this address (it has been configured as the wrong thing) is not read as this.
		if kind, ok := kindOf(service); !ok || kind != m.kind {
			return result
		}

		result.Battery = batteryOf(service)
	}

	if reported := reportedBy(a.ManufacturerData[companyID]); reported != nil {
		if reading, ok := m.read(reported); ok {
			result.Reading = &reading
		}
	}

	return result
}
