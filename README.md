# VoLTE Gateway for ImmortalWrt

Standalone LuCI application and service for a Quectel cellular voice gateway.
Initial target: ImmortalWrt x86_64, EC20C, ModemManager-managed QMI data, Asterisk/PJSIP.

## Status

This repository contains an early development scaffold and a read-only ModemManager
status path. It is **not yet a working VoLTE implementation** and must not be treated
as production-ready.

The EC20C / China Telecom IMS profile, audio path, AT port ownership, and Asterisk
channel-driver compatibility must be verified on the actual modem before enabling calls.

## Packages

- `luci-app-volte-gateway`: LuCI JavaScript UI, menu and rpcd ACL.
- `volte-gatewayd`: read-only ModemManager D-Bus status collector.
- `volte-gateway-ubus`: read-only ubus object exposing the daemon's status snapshot.
- `asterisk-config-volte`: isolated Asterisk configuration templates (later phase).
- `asterisk-chan-quectel`: integration placeholder; upstream driver is not assumed compatible.

## Safety invariants

1. ModemManager remains the owner of the data connection.
2. No AT commands are sent by the status collector or LuCI UI.
3. No modem reset, MBN selection, firmware command, or network reconfiguration is performed.
4. The plugin does not open serial ports or compete with ModemManager.
5. SIP/RTP must be restricted to trusted interfaces; prefer WireGuard.
6. `voice_ready` remains false until IMS, audio, port ownership, and end-to-end call tests pass.

## Read-only status path

- `volte-gatewayd` reads ModemManager's D-Bus ObjectManager objects.
- It reports modem identity/state/ports, 3GPP network registration, operator identity,
  and whether ModemManager exposes its Voice interface and call objects.
- It atomically publishes `/var/run/volte-gateway/status.json` with mode 0640.
- `volte-gateway-ubus` exposes the snapshot as ubus object `volte-gateway`, method `status`.
- LuCI reads that method through rpcd ACL.

A missing D-Bus service is reported as unavailable/unknown, not as an absent modem.
The ubus bridge rejects missing or stale snapshots. 3GPP network registration is
not IMS registration; Voice interface presence does not prove VoLTE support or an
operational audio path. No IMS-ready state is synthesized.

## APK build

GitHub Actions builds the three packages as **APK** for ImmortalWrt 25.12.2 x86/64
using the official release SDK. The workflow pins the SDK archive SHA-256, enables
`CONFIG_USE_APK=y`, builds the local packages, verifies that all three APKs exist,
and publishes them as a workflow artifact.

The artifact contains `volte-gatewayd`, `volte-gateway-ubus`, and
`luci-app-volte-gateway`. This workflow produces APK packages, not IPK packages.

```sh
echo 'src-link volte-gateway /path/to/volte-gateway' >> feeds.conf
./scripts/feeds update volte-gateway
./scripts/feeds install -a
make menuconfig
```

## First hardware validation

Capture before enabling any voice functionality:

```sh
ubus call system board
uname -a
opkg print-architecture 2>/dev/null || apk --print-arch
lsusb -nn
mmcli -L
mmcli -m 0 --list-ports
```

Do not assume a particular `/dev/ttyUSB*` port is available for voice. Determine actual
port roles and ModemManager ownership first.
