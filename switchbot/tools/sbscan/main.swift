// sbscan prints the advertisements of nearby SwitchBot devices, and nothing else: anything that lists service 0xFD3D or has
// manufacturer data under company ID 0x0969. Passive; it never connects. macOS only. See ../../README.md for how to build and use it.
//
//   sbscan [seconds]     (default 45)
import CoreBluetooth
import Foundation

func hex(_ d: Data) -> String { d.map { String(format: "%02x", $0) }.joined() }

final class Scanner: NSObject, CBCentralManagerDelegate {
    var mgr: CBCentralManager!
    var seen = 0
    override init() { super.init(); mgr = CBCentralManager(delegate: self, queue: nil) }
    func centralManagerDidUpdateState(_ c: CBCentralManager) {
        print("state:", c.state.rawValue)
        if c.state == .poweredOn {
            c.scanForPeripherals(withServices: nil, options: [CBCentralManagerScanOptionAllowDuplicatesKey: true])
        }
    }
    func centralManager(_ c: CBCentralManager, didDiscover p: CBPeripheral, advertisementData ad: [String: Any], rssi: NSNumber) {
        let sd = ad[CBAdvertisementDataServiceDataKey] as? [CBUUID: Data] ?? [:]
        let md = ad[CBAdvertisementDataManufacturerDataKey] as? Data
        let uuids = (ad[CBAdvertisementDataServiceUUIDsKey] as? [CBUUID] ?? []).map { $0.uuidString }
        let isSB = sd.keys.contains { $0.uuidString.uppercased().contains("FD3D") }
            || (md.map { $0.count >= 2 && $0[0] == 0x69 && $0[1] == 0x09 } ?? false)
            || uuids.contains { $0.uppercased().contains("FD3D") }
        guard isSB else { return }
        seen += 1
        let name = ad[CBAdvertisementDataLocalNameKey] as? String ?? p.name ?? ""
        let sds = sd.map { "\($0.key.uuidString)=\(hex($0.value))" }.joined(separator: " ")
        print("t=\(Int(Date().timeIntervalSince1970)) rssi=\(rssi) name=\"\(name)\" uuids=\(uuids) svc[\(sds)] mfr[\(md.map(hex) ?? "")]")
        fflush(stdout)
    }
}
let s = Scanner()
let seconds = CommandLine.arguments.count > 1 ? Double(CommandLine.arguments[1]) ?? 45 : 45
DispatchQueue.main.asyncAfter(deadline: .now() + seconds) { print("done, matched=\(s.seen)"); exit(0) }
RunLoop.main.run()
