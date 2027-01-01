//go:build linux

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const version = "0.1.0"

type readInput struct {
	Channel int `json:"channel" jsonschema:"Single-ended analog input, 0 through 3"`
}

type reading struct {
	Channel int `json:"channel"`
	Raw int `json:"raw"`
	Volts float64 `json:"volts_estimate"`
	ReferenceVolts float64 `json:"reference_volts"`
	ObservedAt string `json:"observed_at"`
	Simulated bool `json:"simulated"`
}

type description struct {
	Role string `json:"role"`
	Name string `json:"name"`
	Converter string `json:"converter"`
	Channels int `json:"channels"`
	ResolutionBits int `json:"resolution_bits"`
	ReferenceVolts float64 `json:"reference_volts"`
	Simulated bool `json:"simulated"`
	IdentityEvidence string `json:"identity_evidence"`
	Calibration string `json:"calibration"`
}

func newServer(source adc, reference float64, simulated bool) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "to.rpi-probe", Version: version}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name: "describe_probe",
		Description: "Describe the declared measurement capabilities. This is self-description, not proof of device identity or calibration.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, description, error) {
		return nil, description{
			Role: "TO", Name: "to.rpi-probe", Converter: "PCF8591",
			Channels: 4, ResolutionBits: 8, ReferenceVolts: reference,
			Simulated: simulated, IdentityEvidence: "none", Calibration: "unverified",
		}, nil
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "read_voltage",
		Description: "Read a single-ended ADC channel (0..3). Returns the raw 8-bit measurement, estimated voltage and observation time. No calibration or physical identity is asserted.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input readInput) (*mcp.CallToolResult, reading, error) {
		if input.Channel < 0 || input.Channel > 3 {
			return nil, reading{}, fmt.Errorf("channel must be 0..3")
		}
		if err := ctx.Err(); err != nil {
			return nil, reading{}, err
		}
		raw, err := source.Read(input.Channel)
		if err != nil {
			return nil, reading{}, err
		}
		return nil, reading{
			Channel: input.Channel, Raw: int(raw),
			Volts: reference * float64(raw) / 256,
			ReferenceVolts: reference, ObservedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Simulated: simulated,
		}, nil
	})
	return server
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func loopbackAddress(address string) bool {
	host, _, err := net.SplitHostPort(address)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}

func serveHTTP(ctx context.Context, server *mcp.Server, address string) error {
	if !loopbackAddress(address) {
		return fmt.Errorf("HTTP must bind to an explicit loopback IP; use a trusted tunnel for remote access")
	}
	handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: 64 * 1024})
	mux := http.NewServeMux()
	mux.Handle("/mcp", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Native clients only. Reject browser origins and non-loopback hosts.
		if r.Header.Get("Origin") != "" || !loopbackAddress(r.Host) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	httpServer := &http.Server{
		Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second,
		MaxHeaderBytes: 16 * 1024,
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Printf("MCP listening at http://%s/mcp", listener.Addr())
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdown)
	}()
	err = httpServer.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func run() error {
	device := flag.String("i2c-device", env("PROBE_I2C_DEVICE", "/dev/i2c-1"), "Linux I2C device")
	addressText := flag.String("address", env("PROBE_I2C_ADDRESS", "0x48"), "PCF8591 I2C address")
	referenceText := flag.String("reference-volts", env("PROBE_REFERENCE_VOLTS", "3.3"), "Configured ADC reference voltage")
	listen := flag.String("listen", env("PROBE_LISTEN", "[::1]:8080"), "Loopback HTTP listen address")
	stdio := flag.Bool("stdio", false, "Serve MCP over standard input/output instead of HTTP")
	simulate := flag.Bool("simulate", false, "Use deterministic simulated readings, never physical evidence")
	flag.Parse()
	reference, err := strconv.ParseFloat(*referenceText, 64)
	if err != nil || math.IsNaN(reference) || math.IsInf(reference, 0) || reference <= 0 || reference > 6 {
		return fmt.Errorf("invalid reference voltage")
	}
	address, err := strconv.ParseUint(*addressText, 0, 7)
	if err != nil || address < 0x48 || address > 0x4f {
		return fmt.Errorf("invalid PCF8591 address")
	}
	var source adc = simulatedADC{}
	if !*simulate {
		sensor, file, err := openADC(*device, uint(address))
		if err != nil {
			return err
		}
		defer file.Close()
		source = sensor
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	server := newServer(source, reference, *simulate)
	if *stdio {
		return server.Run(ctx, &mcp.StdioTransport{MaxLineLength: 64 * 1024})
	}
	return serveHTTP(ctx, server, *listen)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
