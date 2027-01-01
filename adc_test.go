//go:build linux

package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type fakeBus struct {
	command []byte
	result []byte
	err error
}

func (b *fakeBus) Write(p []byte) (int, error) {
	b.command = append([]byte(nil), p...)
	return len(p), nil
}

func (b *fakeBus) Read(p []byte) (int, error) {
	return copy(p, b.result), b.err
}

func TestPCF8591(t *testing.T) {
	bus := &fakeBus{result: []byte{99, 123}}
	p := &pcf8591{bus: bus}
	got, err := p.Read(3)
	if err != nil || got != 123 || !bytes.Equal(bus.command, []byte{3}) {
		t.Fatalf("got %d, command %v, error %v", got, bus.command, err)
	}
	if _, err := p.Read(4); err == nil {
		t.Fatal("invalid channel accepted")
	}
	bus.result = []byte{1}
	if _, err := p.Read(0); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("short read: %v", err)
	}
	bus.err = errors.New("I2C unavailable")
	if _, err := p.Read(0); err == nil {
		t.Fatal("bus failure hidden")
	}
}
