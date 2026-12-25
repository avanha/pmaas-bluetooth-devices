# switchbot

SwitchBot's Bluetooth devices that **broadcast** what they measure, so need no connection, pairing or active scan. Today: the
Indoor/Outdoor Thermo-Hygrometer (model **W3400010**, `switchbot.OutdoorMeter`).

This file is for the next person (or the next Claude) adding a SwitchBot device: what they all have in common, how we found out,
how to capture a new one, and the checklist. Read it before capturing anything.

## Using it

```go
conf := bluetooth.NewPluginConfig()
conf.Recognize(devices.All()...) // includes this package; or switchbot.All() for just these

// Optional, once you know which unit is which:
conf.Add(switchbot.OutdoorThermometer("CE:1B:C2:C6:45:44", "Patio"))
```

**Without any config** a SwitchBot is recognized and listed as `SwitchBot Outdoor Meter 4544`: the model's title and the last two
bytes of its address. The device advertises no name of its own, so without this it would not be listed at all. When a new unit
arrives, find it in the Bluetooth list under that name, read its address, and add an `OutdoorThermometer(address, name)` line to
give it a friendly name. A configured name replaces the default; the entity is the same one.

To tell two units apart before they are named: warm one in your hand and watch which card's temperature jumps.

## What a SwitchBot advertises

Every SwitchBot uses the same two structures (`frame.go` has the code and the same table):

**Service data under 16-bit UUID `0xFD3D`**

| Byte | Meaning |
|------|---------|
| 0 | The **kind** of device, in the low 7 bits. `0x77` (`'w'`) is the outdoor meter. Other kinds in the wild: `'T'` 0x54 Meter, `'i'` 0x69 Meter Plus, `'H'` bot, `'c'` curtain, `'o'` lock. (From memory of other projects, not captured here; verify.) |
| 1 | Status bits, differ by device |
| 2 | Battery percentage in the low 7 bits |

**Manufacturer data under company ID `0x0969`** (Woan Technology; SwitchBot is a brand of it). Offsets are into the data *after* the
company ID:

| Bytes | Meaning |
|-------|---------|
| 0..5 | The device's **own address**, as written (`CE:1B:C2:C6:45:44`). Nothing is printed on the unit; this is where to read it from |
| 6 | A counter that changes when the device takes a new measurement, not with each advertisement: it stayed at `0x6e` across 7 repeats of one frame, and earlier moved `64`, `65`, `6c` between readings |
| 7 | Status bits |
| 8.. | What the device reports. Specific to the device |

For the outdoor meter, the reported part starts with three bytes of reading:

| Byte | Meaning |
|------|---------|
| 0 | Low 4 bits: tenths of a degree |
| 1 | Low 7 bits: whole degrees. **Top bit SET means the temperature is at or above zero** (the opposite of the usual sign bit, and the opposite of Govee). Clear means below zero |
| 2 | Low 7 bits: humidity percentage |

Captured example (the unit settled next to a Govee that read 20.4 °C / 30%; it decoded as 20.6 °C / 27%):

```
manufacturer 0x0969:  ce1bc2c64544 6e 06 | 06 94 1b | 00
                      address      cnt st   temp hum
service 0xFD3D:       77 40 e4        kind 'w', status, battery 0x64 = 100%
```

`06 94` is 0x14 = 20 whole degrees (top bit set: positive) and 6 tenths. `1b` is 27.

## Things that are easy to get wrong

* **The reading and the battery are in different structures.** A source may deliver them in different advertisements, so `Hear` reads
  what is there and says nothing about what is not. Never require both.
* **Identify by the kind byte, not by the UUID.** `0xFD3D` is every SwitchBot's: bots, curtains, locks. A model that identified on the
  UUID would take a neighbor's lock for a thermometer. The plugin keeps each device's service data (not manufacturer data) in the
  fields `Identify` sees for exactly this; this device lists no service UUIDs at all.
* **The rule cannot be narrower than the UUID.** A `bluetooth.Rule` cannot look at the kind byte, so sources forward every
  SwitchBot they hear, including the neighbors', and `Identify` sorts them out.
* **Source-side coalescing works, but a new measurement is never "identical".** The shared `Coalescer` drops repeats of an identical
  payload, and the outdoor meter repeats one frame until it takes its next measurement, when the counter in byte 6 changes. So a source
  forwards the first frame of each measurement and drops the repeats (after its window it forwards one again, as a heartbeat). The
  volume is small either way, and the bluetooth plugin only reports a change when a value changes.
* **Below zero is untested against a real unit.** It is decoded as documented for SwitchBot's thermometers (see the table), and
  covered by `TestTemperatureAndHumidityDecoding`, but it has not been seen from a device. Check it the first cold night: the
  card should show a sensible negative number, not `+127`.
* **Check against something else.** The first captures decoded plausibly but were 2.5 °C off because the unit had been in a hand. Put
  it beside a reference sensor and let it settle (10 to 15 minutes) before trusting a decode. Agreement to 0.2 °C is what a good
  decode looks like.
* **A device's own app is the best reference, but compare only at a steady temperature.** The outdoor meter advertises its last
  measurement, and the app reads a fresher one, so while the temperature is changing PMAAS trails the app (it read 1.2 °C high, then
  0.6, then 0 as a unit moved from indoors to outdoors and the cooling slowed). It is lag, not a decoding error: PMAAS and the app
  agreed exactly on humidity throughout, and on temperature (14.5 °C) once it was steady. Humidity is a whole number and the
  temperature has one decimal, as in the app.
* **macOS hides the address.** CoreBluetooth gives an application a per-machine UUID instead of an address, and `sbscan` below prints no
  address for that reason. Read it from the manufacturer data, bytes 0..5. (BlueZ and ESPHome proxies give the real address.)
* **A device that advertises no name is never listed by the plugin**, unless its model implements `bluetooth.DefaultNamer`. This one
  does. A new model that advertises no name needs it too.

## Adding a SwitchBot device

1. **Capture it** (below). Get several frames, and the values the SwitchBot app shows at that moment, or a reference sensor beside it.
2. **Find the kind byte** (service data byte 0, low 7 bits) and where the reading is in the manufacturer data. Compare with the tables
   above before assuming it differs: the Meter family shares a layout.
3. **Add a value** next to `OutdoorMeter` in `outdoor.go`, or a new file if it is a different family:

   ```go
   var Meter bluetooth.DeviceModel = &thermometer{
       kind:  'T',
       name:  "SwitchBot W...",       // make and model, as printed on the unit
       title: "SwitchBot Meter",      // an unnamed unit is "<title> <last 4 hex of the address>"
       read:  func(reported []byte) (bluetooth.Environment, bool) { ... },
   }
   ```

   `thermometer` (in `thermometer.go`) is the whole model for a device that reports a temperature and humidity. A device that is
   not a thermometer (a button, a contact sensor, a motion sensor) needs its own type implementing `bluetooth.DeviceModel`. Reuse
   `kindOf`, `batteryOf` and `reportedBy` from `frame.go`, and `bluetooth.IBeaconPresses`-style helpers in `pmaas-spi` where they fit.
4. **Register it**: add it to `All()` in `switchbot.go`, and add a builder like `OutdoorThermometer(address, name)`. (`devices.All()`
   picks it up through `switchbot.All()`.)
5. **Tests** (copy `switchbot_test.go`): captured frames as known answers (put the reference reading in a comment), a below-zero
   case, short and wrong-kind data that must not panic, `Identify` positive and negative, rules, the default name, the builder.
6. **Update this file**: the kinds table, and anything you found that was surprising. That is the point of it.
7. The plugin (`pmaas-plugin-bluetooth`) needs no change for another model. If one seems to, read `ingest.go`'s `keepServiceData` first.

## Capturing a device

### macOS (what was used for the first capture)

`tools/sbscan` is a small passive CoreBluetooth scanner. It prints only SwitchBot advertisements (service `0xFD3D` or manufacturer
`0x0969`), never anyone else's, and never connects.

```sh
cd tools/sbscan
swiftc -O main.swift -o sbscan \
  -Xlinker -sectcreate -Xlinker __TEXT -Xlinker __info_plist -Xlinker Info.plist
./sbscan 45        # seconds; the default is 45
```

The `Info.plist` is embedded because macOS kills a Bluetooth program that has no usage description. The first run may ask the
terminal for Bluetooth permission (System Settings, Privacy & Security, Bluetooth).

Output, one line per advertisement CoreBluetooth reports (it often reports each twice):

```
t=1798227372 rssi=-54 name="" uuids=[] svc[FD3D=7740e4] mfr[6909ce1bc2c645446e0606941b00]
```

`mfr[...]` starts with the company ID **little-endian** (`6909` is `0x0969`), then the data. The address is the next six bytes. If
several devices are around, tell them apart by that address, and warm the one you want.

The outdoor meter sent a burst of a few frames and then nothing for tens of seconds, so scan for a minute rather than ten seconds.

### Linux / the Pi

Not tried for a SwitchBot yet, so check these before relying on them. `bluezwatch` (in the repo root, built for linux-amd64 and
linux-arm64) was written to watch BlueZ advertisements; I have not run it. An ESPHome Bluetooth proxy sends raw advertising data,
which is exactly what `bttest.Advert(t, address, "hex")` takes, so a proxy source is the likeliest way to get a capture with the real
address. Write down here what works.

### Turning a capture into a test

`bttest.Advert` takes raw advertising data, which is a list of `length, type, data` structures. For this family:

```
02 01 06                          flags
0f ff 6909 <12 bytes>             manufacturer data: length 15, type 0xff, company 0x0969 little-endian
06 16 3dfd 7740e4                 service data: length 6, type 0x16, UUID 0xFD3D little-endian, 3 bytes
```

`advert(counter, reading)` in `switchbot_test.go` builds this. Mind the lengths: a stray byte (`0616 00 3dfd ...`) makes the structure
parse as something else, and the symptom is a model that "reads nothing".

## Where things live

| What | Where |
|------|-------|
| Frame layout, shared decoding | `frame.go` |
| A thermometer as a value (kind, name, reader) | `thermometer.go` |
| The outdoor meter | `outdoor.go` |
| `All()`, builders | `switchbot.go` |
| Default name for unnamed devices | `bluetooth.DefaultNamer`, `bluetooth.AddressSuffix` in `pmaas-spi/bluetooth/model.go` |
| Keeping service data so `Identify` can see the kind | `keepServiceData` in `pmaas-plugin-bluetooth/ingest.go` |
| Scanner | `tools/sbscan` |
