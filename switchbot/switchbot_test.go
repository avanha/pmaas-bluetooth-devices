package switchbot_test

import (
	"testing"

	"github.com/avanha/pmaas-bluetooth-devices/switchbot"
	"github.com/avanha/pmaas-spi/bluetooth"
	"github.com/avanha/pmaas-spi/bluetooth/bttest"
)

const address = "CE:1B:C2:C6:45:44"

// advert is what the outdoor meter advertises: flags, manufacturer data under 0x0969 (its address, a counter, a status byte, the
// reading, a trailing byte), and service data under 0xFD3D (kind 'w', status, battery). The three readings are from a unit that was
// being warmed in a hand and left to settle; they are captured.
func advert(counter string, reading string) string {
	return "020106" + "0fff6909" + "ce1bc2c64544" + counter + "06" + reading + "00" + "0616" + "3dfd" + "7740e4"
}

var (
	frame1 = advert("64", "059719") // 23.5, 25
	frame2 = advert("65", "099619") // 22.9, 25
	frame3 = advert("6c", "03951c") // 21.3, 28

	// frame4 is the known answer: the unit left beside a Govee GVH5075 until both had settled, which read 20.4 and 30 at the time.
	// Two cheap sensors, so the temperature agrees to 0.2 and the humidity to 3.
	frame4 = advert("6e", "06941b") // 20.6, 27
)

// serviceOnly and manufacturerOnly are what a source that delivers them separately gives.
const (
	serviceOnly      = "020106" + "0616" + "3dfd" + "7740e4"
	manufacturerOnly = "020106" + "0fff6909" + "ce1bc2c64544" + "6c" + "06" + "03951c" + "00"
)

func hear(t *testing.T, data string) bluetooth.Result {
	t.Helper()

	return bttest.Feed(switchbot.OutdoorMeter.New(), bttest.Advert(t, address, data))[0]
}

func TestReadsTheCapturedAdvertisements(t *testing.T) {
	for _, c := range []struct {
		frame       string
		temperature float32
		humidity    float32
	}{{frame1, 23.5, 25}, {frame2, 22.9, 25}, {frame3, 21.3, 28}, {frame4, 20.6, 27}} {
		result := hear(t, c.frame)

		if result.Reading == nil || result.Reading.Temperature != c.temperature || result.Reading.Humidity != c.humidity ||
			!result.Reading.HasHumidity || result.Battery == nil || *result.Battery != 100 {
			t.Errorf("%s: %+v", c.frame, result)
		}
	}
}

func TestTheServiceDataAndTheManufacturerDataAreEachReadOnTheirOwn(t *testing.T) {
	if r := hear(t, serviceOnly); r.Reading != nil || r.Battery == nil || *r.Battery != 100 {
		t.Errorf("service data only: %+v", r)
	}

	if r := hear(t, manufacturerOnly); r.Battery != nil || r.Reading == nil || r.Reading.Temperature != 21.3 {
		t.Errorf("manufacturer data only: %+v", r)
	}
}

func fields(service []byte, manufacturer []byte) bluetooth.Fields {
	f := bluetooth.Fields{}

	if service != nil {
		f.ServiceData = map[string][]byte{bluetooth.UUID16(0xfd3d): service}
	}

	if manufacturer != nil {
		f.ManufacturerData = map[uint16][]byte{0x0969: manufacturer}
	}

	return f
}

func heard(f bluetooth.Fields) bluetooth.Result {
	return switchbot.OutdoorMeter.New().Hear(&bluetooth.AdvertisementEvent{Fields: f}, bttest.Start)
}

// manufacturer is manufacturer data with the reading in it: an address, a counter, a status byte and then the three bytes.
func manufacturer(reading ...byte) []byte {
	return append([]byte{0xce, 0x1b, 0xc2, 0xc6, 0x45, 0x44, 0x01, 0x06}, reading...)
}

func TestTemperatureAndHumidityDecoding(t *testing.T) {
	for name, c := range map[string]struct {
		reading     []byte
		temperature float32
		humidity    float32
	}{
		// The top bit of the second byte is set at or above zero: 0x80|23 is +23, and 0x05 is half a degree over.
		"positive":      {[]byte{0x05, 0x80 | 23, 25}, 23.5, 25},
		"zero":          {[]byte{0x00, 0x80 | 0, 40}, 0, 40},
		"just above":    {[]byte{0x01, 0x80 | 0, 40}, 0.1, 40},
		"hottest":       {[]byte{0x09, 0x80 | 127, 100}, 127.9, 100},
		"just below":    {[]byte{0x01, 0x00, 40}, -0.1, 40},
		"below zero":    {[]byte{0x05, 0x00 | 12, 70}, -12.5, 70},
		"high nibble":   {[]byte{0xf5, 0x80 | 20, 55}, 20.5, 55}, // the high bits of the first byte are not the tenths
		"humidity flag": {[]byte{0x05, 0x80 | 20, 0x80 | 55}, 20.5, 55},
	} {
		r := heard(fields(nil, manufacturer(c.reading...)))

		if r.Reading == nil || r.Reading.Temperature != c.temperature || r.Reading.Humidity != c.humidity {
			t.Errorf("%s: %+v", name, r.Reading)
		}
	}
}

func TestAReadingThatCannotBeOneIsNotAReading(t *testing.T) {
	for name, reading := range map[string][]byte{
		"tenths over nine":  {0x0a, 0x80 | 20, 50},
		"humidity over 100": {0x05, 0x80 | 20, 101},
	} {
		if r := heard(fields(nil, manufacturer(reading...))); r.Reading != nil {
			t.Errorf("%s: %+v", name, r.Reading)
		}
	}
}

func TestNothingToReadIsNotAReadingAndShortOrOtherDataDoesNotPanic(t *testing.T) {
	for name, f := range map[string]bluetooth.Fields{
		"nothing":                       {},
		"manufacturer data too short":   fields(nil, []byte{0xce, 0x1b, 0xc2, 0xc6, 0x45, 0x44, 0x01, 0x06}),
		"manufacturer data one short":   fields(nil, manufacturer(0x05, 0x97)),
		"empty manufacturer data":       fields(nil, []byte{}),
		"another company":               {ManufacturerData: map[uint16][]byte{0x004c: manufacturer(0x05, 0x97, 0x19)}},
		"empty service data":            fields([]byte{}, nil),
		"service data without battery":  fields([]byte{0x77, 0x40}, nil),
		"another kind of switchbot":     fields([]byte{0x54, 0x40, 0xe4}, manufacturer(0x05, 0x97, 0x19)),
		"another kind, flag bit set":    fields([]byte{0xd4, 0x40, 0xe4}, nil),
		"battery that can't be a level": fields([]byte{0x77, 0x40, 0x7f}, nil),
	} {
		if r := heard(f); !r.IsEmpty() {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestTheKindByteIgnoresItsTopBit(t *testing.T) {
	if r := heard(fields([]byte{0x77 | 0x80, 0x40, 0x50}, nil)); r.Battery == nil || *r.Battery != 0x50 {
		t.Errorf("%+v", r)
	}
}

func TestIdentifiesByTheKindInTheServiceDataNotByTheUUIDAlone(t *testing.T) {
	if !switchbot.OutdoorMeter.Identify(bttest.Known(t, frame1)) || !switchbot.OutdoorMeter.Identify(bttest.Known(t, serviceOnly)) {
		t.Error("the outdoor meter was not identified")
	}

	// The manufacturer data alone does not say what it is.
	if switchbot.OutdoorMeter.Identify(bttest.Known(t, manufacturerOnly)) {
		t.Error("identified from manufacturer data alone")
	}

	// Another SwitchBot (a Meter is 'T', 0x54) is not this one, though it advertises under the same UUID.
	if switchbot.OutdoorMeter.Identify(bttest.Known(t, "020106"+"0616"+"3dfd"+"540000")) {
		t.Error("another SwitchBot was identified")
	}

	if switchbot.OutdoorMeter.Identify(bttest.Known(t, "02011a020a0c0aff4c001005031cbf6469")) {
		t.Error("an Apple device was identified")
	}
}

func TestRulesAreValidAndWantSwitchBotsAndNothingElse(t *testing.T) {
	for _, rule := range switchbot.OutdoorMeter.Rules() {
		if err := rule.Validate(); err != nil {
			t.Errorf("%s: %v", rule.Name, err)
		}
	}

	wanted := func(data string) bool {
		return bluetooth.MatchAny(switchbot.OutdoorMeter.Rules(), bttest.Advert(t, address, data)) != nil
	}

	if !wanted(frame1) || !wanted(serviceOnly) || wanted("02011a020a0c0aff4c001005031cbf6469") {
		t.Error("the rules want the wrong things")
	}
}

func TestAnUnnamedDeviceIsNamedByItsModelAndTheEndOfItsAddress(t *testing.T) {
	namer, ok := switchbot.OutdoorMeter.(bluetooth.DefaultNamer)
	if !ok {
		t.Fatal("the model gives no default name")
	}

	if got := namer.DefaultName(address); got != "SwitchBot Outdoor Meter 4544" {
		t.Errorf("%q", got)
	}

	if got := namer.DefaultName("CE:1B:C2:C6:12:34"); got != "SwitchBot Outdoor Meter 1234" {
		t.Errorf("%q", got)
	}
}

func TestOutdoorThermometerIsNamedByAddress(t *testing.T) {
	c := switchbot.OutdoorThermometer("ce-1b-c2-c6-45-44", "Patio")

	if c.(bluetooth.Addressed).Address() != address || c.Name() != "Patio" || c.Kind() != bluetooth.KindThermometer ||
		c.(bluetooth.MakeAndModeler).MakeAndModel() != "SwitchBot W3400010" {
		t.Errorf("%+v", c)
	}

	defer func() {
		if recover() == nil {
			t.Error("a bad address did not panic")
		}
	}()

	switchbot.OutdoorThermometer("nope", "x")
}

func TestAllIsTheModelsAndEachIsAThermometerWithItsOwnName(t *testing.T) {
	seen := map[string]bool{}

	for _, model := range switchbot.All() {
		if model.Kind() != bluetooth.KindThermometer || model.Name() == "" || seen[model.Name()] {
			t.Errorf("%s", model.Name())
		}

		seen[model.Name()] = true
	}

	if len(seen) == 0 {
		t.Error("no models")
	}
}
