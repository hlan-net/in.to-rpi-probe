# in.to/rpi-probe

A small TO device for the [in.to reference architecture](https://github.com/hlan-net/in.to).
Its MCP implementation name is `to.rpi-probe`.

This experimental implementation targets the original Raspberry Pi Zero W and an
Adafruit PCF8591 breakout. The probe exposes analog measurements, not general
I²C or GPIO access. It does not own the IN device's goals and does not require
the IN firmware to know which ADC is installed.

**Status:** initial implementation; hardware validation, runtime measurements,
and release approval are pending.

## Capabilities

The MCP server describes itself and advertises two tools:

| Tool | Purpose |
| --- | --- |
| `describe_probe` | Declared ADC properties, reference voltage, simulation and identity status |
| `read_voltage` | Single-ended analog input, channel 0–3, raw 8-bit value, estimated voltage and timestamp |

An observation is not a claim of truth or device identity. The IN device
must assess the relevance, freshness, and consistency of readings against its
goals and other evidence. The PCF8591 has no cryptographically verified identity
in this implementation. See [validation and trust](docs/validation.md).

## Hardware

- Original Raspberry Pi Zero W, Raspberry Pi OS Lite (32-bit).
- Adafruit PCF8591 breakout, typically at I²C address 0x48.
- 3.3 V-compatible wiring and a shared ground. Check the breakout documentation
  and input limits before attaching signals. Never connect mains or unknown
  voltages directly to an analog input.
- Enable the Linux I²C interface and verify access to `/dev/i2c-1` for the
  chosen service account. Refer to the [Adafruit guide](https://learn.adafruit.com/adafruit-pcf8591-adc-dac).

I²C is internal to the TO device, not the IN/TO protocol. The analog output
(DAC) is not exposed or enabled; do not attach a load expecting a driven output.

The estimate is `raw * configured_reference_volts / 256`, not a calibrated
instrument reading. The reference setting must match the hardware.

## Native build and installation

Go 1.25 or newer is required to build. Cross-compilation is supported:

```sh
go mod tidy
go test ./...
sh scripts/build-deb.sh armhf    # ARMv6 executable, Raspberry Pi OS armhf
sh scripts/build-deb.sh arm64
sh scripts/build-deb.sh amd64
```

On the original Zero W, install the armhf package:

```sh
sudo apt install ./in.to-rpi-probe_0.1.0_armhf.deb
```

The package does not start or enable the service until explicitly requested.
Review `/etc/default/in.to-rpi-probe` first. The service uses a dynamic,
unprivileged user with supplementary `i2c` access; that group must exist and
have permission to access the device. Changing the I²C device path also
requires changing the systemd DeviceAllow setting via a drop-in.

```sh
sudo systemctl enable --now in.to-rpi-probe
systemctl status in.to-rpi-probe
```

The default MCP endpoint is `http://[::1]:8080/mcp`. HTTP is restricted to
explicit loopback addresses, including IPv4 loopback if configured. There is
no unauthenticated LAN listener. Use an authenticated tunnel; for example:

```sh
ssh -N -L 8080:[::1]:8080 user@probe-host
```

Then use `http://127.0.0.1:8080/mcp` locally. Alternatively run a single stdio
session via an existing SSH connection:

```sh
ssh -T user@probe-host /usr/bin/in.to-rpi-probe --stdio
```

Ensure the SSH user has I²C access and stop the HTTP service before using
another process against the same converter. SSH host key verification must
remain enabled. Do not equate SSH server authentication with physical sensor
identity. These are configured connection hints, not automatic discovery.

For software-only experiments, run `go run . --stdio --simulate`. Simulated
observations are explicitly labelled and must not be accepted as evidence from
a physical ADC.

## Container

The intended image registry is GitHub Container Registry (GHCR):
`ghcr.io/hlan-net/in.to-rpi-probe`. No image has been published yet.

For Linux amd64 and arm64, build the static binaries and the scratch image:

```sh
sh scripts/build-binary.sh amd64
sh scripts/build-binary.sh arm64
docker buildx build --platform linux/arm64 --load -t probe:local .
```

Run it with only the required device and supplementary group (on a Linux host):

```sh
docker run --rm -i --read-only \
  --device /dev/i2c-1 \
  --group-add "$(stat -c '%g' /dev/i2c-1)" \
  probe:local
```

Use a native DEB on the original ARMv6 Zero W. Container builds target ARM64
and AMD64; the ARMv6 container/runtime combination is not a supported target.

Release images and DEB artifacts are to be published via GHCR and GitHub
Releases, respectively, after validation. CI builds only, without publication.

## License

Apache License 2.0.
