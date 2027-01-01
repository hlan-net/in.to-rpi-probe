//go:build linux

package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server := newServer(simulatedADC{}, 3.3, true)
	st, ct := mcp.NewInMemoryTransports()
	go func() { _ = server.Run(ctx, st) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "probe-test", Version: "0.1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	list, err := session.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 2 {
		t.Fatalf("tool discovery: %v, %v", list, err)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "read_voltage", Arguments: map[string]any{"channel": 2},
	})
	if err != nil || result.IsError {
		t.Fatalf("read: %v, %v", result, err)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var value reading
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	if value.Raw != 128 || value.Volts != 1.65 || !value.Simulated {
		t.Fatalf("unexpected reading: %+v", value)
	}
	result, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "read_voltage", Arguments: map[string]any{"channel": 4},
	})
	if err == nil && !result.IsError {
		t.Fatal("invalid channel accepted")
	}
}

func TestLoopback(t *testing.T) {
	for _, a := range []string{"[::1]:8080", "127.0.0.1:8080"} {
		if !loopbackAddress(a) {
			t.Fatalf("rejected %s", a)
		}
	}
	for _, a := range []string{"[::]:8080", "0.0.0.0:8080", "example.com:8080", "localhost:8080"} {
		if loopbackAddress(a) {
			t.Fatalf("accepted %s", a)
		}
	}
}
