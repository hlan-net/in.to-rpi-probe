//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
)

const i2cSlave = 0x0703 // Linux i2c-dev I2C_SLAVE ioctl.

type adc interface {
	Read(channel int) (byte, error)
}

type pcf8591 struct {
	mu sync.Mutex
	bus io.ReadWriter
}

func openADC(path string, address uint) (*pcf8591, *os.File, error) {
	if address < 0x48 || address > 0x4f {
		return nil, nil, fmt.Errorf("PCF8591 address must be in 0x48..0x4f")
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), i2cSlave, uintptr(address))
	if errno != 0 {
		f.Close()
		return nil, nil, fmt.Errorf("select I2C slave: %w", errno)
	}
	return &pcf8591{bus: f}, f, nil
}

func (p *pcf8591) Read(channel int) (byte, error) {
	if channel < 0 || channel > 3 {
		return 0, fmt.Errorf("channel must be 0..3")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	// Four single-ended inputs, no auto-increment, DAC disabled.
	// This is an ADC control write, not a general-purpose I2C write API.
	n, err := p.bus.Write([]byte{byte(channel)})
	if err != nil {
		return 0, fmt.Errorf("select channel: %w", err)
	}
	if n != 1 {
		return 0, io.ErrShortWrite
	}
	var buf [2]byte
	n, err = p.bus.Read(buf[:])
	if err != nil {
		return 0, fmt.Errorf("read ADC: %w", err)
	}
	if n != len(buf) {
		return 0, io.ErrUnexpectedEOF
	}
	// The first result is from the preceding conversion.
	return buf[1], nil
}

type simulatedADC struct{}

func (simulatedADC) Read(channel int) (byte, error) {
	if channel < 0 || channel > 3 {
		return 0, fmt.Errorf("channel must be 0..3")
	}
	return byte(32 + 48*channel), nil
}
