# Validation and trust

## Scope

RPi Probe is a candidate TO implementation for in.to, not a validated
implementation or a safety-rated instrument. The IN device owns the
goal, chooses whether a measurement is useful, and owns any authorization
for reflexes. The TO device exposes its own capabilities using MCP tools.
No device-specific changes to IN firmware should be necessary.

## Provisional evidence

- MCP self-description is a claim, not proof of identity.
- A successful read demonstrates only that a cooperating endpoint produced a
  reading. It does not independently establish a genuine PCF8591, physical
  connection, calibration, or consistency with the environment.
- There is no unique or attested hardware identity at this stage.
- An independently observed, controlled physical stimulus can form a
  functional challenge: change a known input within the permitted range,
  then assess whether the correct channel and measurement respond. An
  endpoint may still spoof the result; independent evidence is necessary.
- A simulated observation is never hardware verification.
- The IN device should initially have no commissioned TO capabilities. Admit
  this probe only if its measurements advance the current goal without
  contradicting stronger evidence. Failed or expired challenges revoke the
  affected trust assumptions and invalidate dependent reflex permissions;
  physical safe-state handling must not rely solely on an IN model response.
- No direct TO-to-TO reflexes or actuator control are provided here.

## Validation checklist

- [ ] CI tests, module resolution lock, cross-builds and package contents.
- [ ] Verify on the original Raspberry Pi Zero W using Raspberry Pi OS Lite.
- [ ] Measure idle and active RSS, latency and CPU usage; aim for idle RSS under
      32 MiB, a target rather than a measured result.
- [ ] Verify all four channels against safe, known input voltages with an
      independent reference instrument.
- [ ] Verify channel selection, first-conversion discard and failed I²C reads.
- [ ] Confirm ADC range, reference voltage, calibration and electrical wiring.
- [ ] Discover tools and read a channel over stdio and loopback MCP HTTP.
- [ ] Validate an authenticated remote locator and interoperability with
      in.to/haamu or another IN implementation.
- [ ] Confirm that loss, contradiction or stale data does not silently become
      trusted evidence; exercise reflex permission invalidation on the IN side.
- [ ] Verify package and container non-root permissions, absence of unintended
      network listeners, removal behavior and measured resource use.
- [ ] Review dependency checksums, CI dependencies, and publication readiness.

Keep results, test setup, machine/runtime specifications and limitations
together. Do not infer the result of a physical test from a passing unit test.
