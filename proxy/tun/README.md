# TUN inbound (layer 3)

This inbound exposes a TUN device so raw IP traffic can enter the same processing pipeline as other inbounds. The daemon does **not** configure addresses, routes, or firewall rules; the operating system must manage the interface and routing.

If you are unsure whether you need this feature, you probably do not. Misconfigured routing can make the host unreachable.

## Configuration

Listen/port settings do not apply: the inbound does not open a TCP/UDP listener. Enable it with a `tun` inbound and a chosen interface name, then configure the OS to bring the interface up and route traffic as required.

Example:

```json
{
  "inbounds": [
    {
      "port": 0,
      "protocol": "tun",
      "settings": {
        "name": "tun0",
        "MTU": 1492
      }
    }
  ]
}
```

Avoid routing default traffic through the TUN device in a way that loops the daemon’s own uplink traffic back into the TUN. Typical fixes are policy routing, static routes to peers, or split routing.

## Platforms

Linux, Windows, macOS, and mobile builds use each platform’s supported mechanisms to obtain a TUN file descriptor where applicable.
