# 05 - KPN SuperWifi Mesh Extender Proxy API (`Devices.Device.<MAC>.SSW:execAPI`)

**Gateway**: KPN Box 12 (`192.168.2.254`)
**Paired Mesh Extender Discovered**: `SW1-000200` (`MAC: 02:00:00:00:02:00`, `IP: 192.168.2.23`, Arcadyan `WE410443B-99s`, Firmware `SW1.C.24.05.03` / `SW1.C.25.14.02`)
**Raw Dump**: [`dumps/authenticated/SuperWifi_Extender_SSW_execAPI.json`](../dumps/authenticated/SuperWifi_Extender_SSW_execAPI.json)

---

## 1. How the MQTT `SSW:execAPI` Proxy Works

Paired KPN SuperWifi extenders (`SW1` / `SW2`) run their own SoftAtHome `prplOS` / `sysbus` stack and maintain a persistent TLS MQTT session (`Protocol: MQTT`, `State: Synced`) to the master KPN Box 12 (`192.168.2.254`).

Instead of requiring clients to log in separately to each extender's IP address (`192.168.2.23`), the master KPN Box 12 exposes an RPC proxy method `execAPI` on `Devices.Device.<EXTENDER_MAC>.SSW`:

```json
{
  "service": "Devices.Device.02:00:00:00:02:00.SSW",
  "method": "execAPI",
  "parameters": {
    "service": "DeviceInfo",
    "method": "get",
    "parameters": {}
  }
}
```

When invoked on `192.168.2.254` (with the gateway's `X-Context` session), the KPN Box 12 encapsulates the inner `{"service", "method", "parameters"}` payload over MQTT to `02:00:00:00:02:00`, executes it on the extender's local `sysbus`, and returns the extender's response inline.

---

## 2. Discovering Paired SuperWifi Extenders

### Method A: `NMC.Devices:findSSW` (Works Unauthenticated & Authenticated)
```json
{"service": "NMC.Devices", "method": "findSSW", "parameters": {}}
```
**Response**:
```json
{"status": ["02:00:00:00:02:00"]}
```

### Method B: `NMC.Devices:getDevice` (Works Unauthenticated & Authenticated)
```json
{"service": "NMC.Devices", "method": "getDevice", "parameters": {"macaddress": "02:00:00:00:02:00"}}
```
Returns the gateway-side representation of the extender, including its backhaul interface (`Layer2Interface: "ETH1"`, `UplinkType: "Ethernet"`), IP address (`192.168.2.23`), and `SSW` synchronization metadata.

---

## 3. Verified `SSW:execAPI` Calls Against `02:00:00:00:02:00`

### 3.1 Extender `DeviceInfo.get`
```json
{
  "status": {
    "Manufacturer": "Arcadyan",
    "ManufacturerOUI": "44FE3B",
    "ModelName": "WE410443B-99",
    "Description": "WE410443B-99 Arcadyan EU",
    "ProductClass": "WE410443B-99s",
    "SerialNumber": "SN00000002",
    "HardwareVersion": "01",
    "SoftwareVersion": "SW1.C.25.14.02",
    "RescueVersion": "SW1.C",
    "ModemFirmwareVersion": "",
    "EnabledOptions": "",
    "AdditionalHardwareVersion": "",
    "AdditionalSoftwareVersion": "",
    "SpecVersion": "1.1",
    "ProvisioningCode": "",
    "UpTime": 86346,
    "FirstUseDate": "0001-01-01T00:00:00Z",
    "DeviceLog": "",
    "VendorConfigFileNumberOfEntries": 0,
    "ManufacturerURL": "www.arcadyan.com",
    "Country": "EU",
    "ExternalIPAddress": "192.168.2.23",
    "DeviceStatus": "Up",
    "NumberOfReboots": 7,
    "UpgradeOccurred": false,
    "ResetOccurred": false,
    "RestoreOccurred": false,
    "StandbyOccurred": false,
    "X_SOFTATHOME-COM_AdditionalSoftwareVersions": "",
    "BaseMAC": "02:00:00:00:02:00"
  }
}
```

### 3.2 Extender `NMC.Wifi.get`
```json
{
  "status": {
    "EnableTarget": "Radio",
    "Enable": true,
    "DisableLocalWiFi": false,
    "TempEnable": true,
    "Status": true,
    "TargetStatus": false,
    "ReadOnlyStatus": true,
    "PairingStatus": "Idle",
    "Scheduler": false,
    "SchedulingOverride": false,
    "SchedulingEnabled": false,
    "SchedulingActivationTimeSlots": "",
    "ConfigurationMode": true,
    "EnableRadioWhenCombined": false,
    "WPSEnable": true,
    "TriggerAutoChannelSelection": false,
    "WPSMode": "Registrar",
    "CurrentState": "SswSync",
    "VAPsEnabled": true,
    "CurrentBackhaul": "Ethernet",
    "AddOnModeState": "Invalid",
    "PINCode": "",
    "AllowButtonDisable": false
  }
}
```

### 3.3 Extender `NMC.Guest.get`
```json
{
  "status": {
    "Enable": true,
    "Status": "Disabled",
    "Address": "",
    "Netmask": "255.255.255.255",
    "DHCPEnable": false,
    "DHCPMinAddress": "",
    "DHCPMaxAddress": "",
    "LeaseTime": 0
  }
}
```

### 3.4 Extender `Time.getTime`
```json
{
  "status": true,
  "data": {
    "time": "Wed, 28 Oct 2026 02:11:03 GMT+0100"
  }
}
```

### 3.5 Extender `NeMo.Intf.lan.getMIBs` (Connected Stations & Radio State on Extender)
Returns the extender's complete `base`, `wlanradio` (`rad2g0`, `rad5g0`), and `wlanvap` (`vap2g0priv`, `vap5g0priv`, including every Wi-Fi client currently associated to the SuperWifi extender and its RSSI/MCS rate!).

### 3.6 Extender `DeviceInfo.MemoryStatus.get` (Extender RAM Telemetry)
```json
{
  "status": {
    "Total": 123256,
    "Free": 38124,
    "Buffered": 2992,
    "Cached": 12596
  }
}
```

### 3.7 Extender `LEDs.LED.get` & `LEDs.LED.Root.set` (Extender RGB Status LED)
Unlike the KPN Box 12 gateway (which exposes individual chassis LEDs `PowerGreen`, `WifiGreen`, `InternetGreen`, etc.), the paired SuperWifi extender exposes `Blue`, `Red`, `Green`, `DimPin`, and the composite `Root` LED (`LEDs.LED.Root`), which can be dimmed or turned off via `{"service": "LEDs.LED.Root", "method": "set", "parameters": {"Brightness": 0}}`:
```json
{
  "status": {
    "Blue": {"CurrentColor": "Off", "Brightness": 255, "BlinkPeriod": 0, "Path": "/var/dev/led/Blue", "CalibrationTable": "0:0,128:128,255:255"},
    "Red": {"CurrentColor": "Off", "Brightness": 255, "BlinkPeriod": 0, "Path": "/var/dev/led/Red", "CalibrationTable": "0:0,128:128,255:255"},
    "Green": {"CurrentColor": "PlainGreen", "Brightness": 255, "BlinkPeriod": 0, "Path": "/var/dev/led/Green", "CalibrationTable": "0:0,128:128,255:255"},
    "Root": {"CurrentColor": "PlainGreen", "Brightness": 255, "BlinkPeriod": 0, "Path": "Red,Green,Blue", "CalibrationTable": "0:0,128:128,255:255"},
    "DimPin": {"CurrentColor": "Off", "Brightness": 255, "BlinkPeriod": 0, "Path": "/sys/class/leds/led_dim_pin", "CalibrationTable": "0:0,128:128,255:255"}
  }
}
```

### 3.8 Live-Verified Extender LED Write: `LEDs.LED.DimPin:set` (2026-12-13)
Verified against `SW1-000200` (firmware `SW1.C.25.14.02`) through the gateway (firmware `V12.C.26.04.06`) with the KPN Box Desktop toggle harness (`desktop/cmd/kpntoggle`). The box's own WebUI (`setSw1SswLed` in `schemas/webui-api-catalog.json`) dims a SuperWifi 1 with `DimPin`, not `Root`.

Request (authenticated, sent to the gateway):
```json
{
  "service": "Devices.Device.02:00:00:00:02:00.SSW",
  "method": "execAPI",
  "parameters": {
    "service": "LEDs.LED.DimPin",
    "method": "set",
    "parameters": {"Brightness": 25}
  }
}
```

- The gateway answered `{"status": true}` in about 67 ms.
- The next `LEDs.LED:get` through `execAPI` read `DimPin.Brightness` 25 within 100 ms; `Root`, `Red`, `Green` and `Blue` stayed at 255.
- Restoring with `{"Brightness": 255}` read back 255 the same way.
- Not yet confirmed: whether the physical light visibly dims (the read-back only shows the value was stored). `LEDs.LED.Root:set` (section 3.7) was not sent.

### 3.9 Error Envelope for a Failed Extender Call
An error raised on the extender comes back in the gateway's outer envelope, with `status` null. Observed for `NMC.WlanTimer:getActivationTimer` `{"InterfaceName": "Wifi"}` sent through `execAPI`:
```json
{"status": null, "errors": [{"error": 1245185, "description": "Interface name is not a valid name", "info": "Wifi"}]}
```
