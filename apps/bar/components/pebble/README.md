# Pebble Bluetooth indicator

The default bar includes separate mouse and keyboard icons. Green means connected;
red means disconnected, missing, ambiguous, or monitoring unavailable. Hover over
the module for the exact status and battery percentage when BlueZ exposes it.
Pair devices with your normal Bluetooth settings first; this module is read-only.

Requires BlueZ and access to its system D-Bus service (`org.bluez`). No active
Bluetooth scanning or pairing is performed. Updates follow BlueZ signals with
periodic reconciliation; bus/service failures are retried automatically.

By default, the module recognizes Logitech Pebble/M350 mice and Pebble Keys/K380
keyboards from BlueZ device names and icons. When multiple devices match, it will
not guess. Pin each device by its Bluetooth address before starting the bar:

```sh
export GOACT_PEBBLE_MOUSE_ADDRESS=AA:BB:CC:DD:EE:01
export GOACT_PEBBLE_KEYBOARD_ADDRESS=AA:BB:CC:DD:EE:02
```

Find the addresses using `bluetoothctl devices`. Overrides also support renamed
devices. Sleep or switching a device to another host may appear disconnected.
