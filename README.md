# VoLTE Gateway for ImmortalWrt

Standalone LuCI application and service for managing a Quectel cellular voice gateway.
Initial target: ImmortalWrt x86_64, EC20C, ModemManager-managed QMI data, Asterisk/PJSIP.

## Status

This repository scaffold defines package boundaries, UCI configuration, procd lifecycle,
LuCI menu/ACL, a first status view, and a small Go service skeleton. It is **not yet a
working VoLTE implementation**. Do not install it on a production router.

The EC20C / China Telecom IMS profile, audio path, AT port ownership, and Asterisk
channel-driver compatibility must be verified on the actual modem before enabling calls.

## Packages

- `luci-app-volte-gateway`: modern LuCI JavaScript UI, menu and rpcd ACL.
- `volte-gatewayd`: privileged backend service and read-only status API foundation.
- `asterisk-config-volte`: isolated Asterisk configuration templates (later phase).
- `asterisk-chan-quectel`: integration placeholder; upstream driver is not assumed compatible.

## Safety invariants

1. ModemManager remains the owner of the data connection.
2. Never issue `AT+CFUN`, modem reset, MBN selection, or firmware commands automatically.
3. Never open an AT TTY already owned by ModemManager.
4. Do not modify ModemManager configuration or UCI network configuration during routine operations.
5. SIP/RTP must be restricted to trusted interfaces; prefer WireGuard.
6. Status is unknown until queried; never render synthetic "registered"/"online" states.

## Build

Add this directory as a package feed or copy `package/` into an ImmortalWrt source tree.
Package recipes target the OpenWrt/ImmortalWrt package build system. Exact dependencies
must be reconciled with the selected ImmortalWrt branch before production builds.

```sh
# In ImmortalWrt source tree
echo 'src-link volte-gateway /path/to/volte-gateway' >> feeds.conf
./scripts/feeds update volte-gateway
./scripts/feeds install -a
make menuconfig
```

Select:
- LuCI -> Applications -> luci-app-volte-gateway
- Utilities -> volte-gatewayd

Build package artifacts:
```sh
make package/luci-app-volte-gateway/compile V=s
make package/volte-gatewayd/compile V=s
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

Do not assume `/dev/ttyUSB2` is available for voice. Determine actual port roles and
ModemManager ownership first.
