// tailcat-box-mcp runs a headless MCP endpoint and its Tailcat loopback forward.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mushroom11s/tailcat-box/internal/adapter"
	"github.com/mushroom11s/tailcat-box/internal/mcpendpoint"
)

const defaultPort = 18672

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: tailcat-box-mcp serve|forward [options]")
	}
	switch args[0] {
	case "serve":
		return serve(ctx, args[1:])
	case "forward":
		return forward(ctx, args[1:])
	default:
		return fmt.Errorf("usage: tailcat-box-mcp serve|forward [options]")
	}
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	stateDir := flags.String("state-dir", "", "private directory containing token and Tailcat state")
	node := flags.String("node", "", "label reported by node_status")
	port := flags.Int("port", defaultPort, "MCP port on loopback and on the Tailcat peer")
	region := flags.String("region", "", "Tailcat DERP region (default: auto)")
	var services []string
	flags.Func("service", "allow read-only status of this systemd service (repeatable)", func(name string) error {
		services = append(services, name)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *stateDir == "" || strings.TrimSpace(*node) == "" || !validPort(*port) {
		return fmt.Errorf("serve requires -state-dir, -node, and a valid -port")
	}

	secret, err := os.ReadFile(filepath.Join(*stateDir, "token"))
	if err != nil {
		return err
	}
	handler, err := mcpendpoint.New(strings.TrimSpace(string(secret)), strings.TrimSpace(*node), services)
	if err != nil {
		return err
	}
	ad := adapter.NewReal()
	identityPath := filepath.Join(*stateDir, "identity.json")
	identity, err := readIdentity(ad, identityPath)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		return err
	}
	defer ln.Close()
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	defer server.Close()
	webErrors := make(chan error, 1)
	go func() { webErrors <- server.Serve(ln) }()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var pinErr error
	events, err := ad.StartPortServe(ctx, "mcp", []adapter.PortMapping{{
		LocalPort: uint16(*port), RemoteHost: "127.0.0.1",
	}}, adapter.PortServeOpts{
		IdentityJSON: identity, Region: *region,
		OnPinned: func(updated string) { pinErr = writePrivate(identityPath, updated+"\n") },
	})
	if err != nil {
		return err
	}
	return waitTunnel(ctx, events, webErrors, func(address string) error {
		if pinErr != nil {
			return pinErr
		}
		if err := writePrivate(filepath.Join(*stateDir, "address"), address+"\n"); err != nil {
			return err
		}
		log.Printf("MCP endpoint ready on %s%s", ln.Addr(), mcpendpoint.Path)
		return nil
	})
}

func forward(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("forward", flag.ContinueOnError)
	addressFile := flags.String("address-file", "", "private file containing the peer's Tailcat address")
	localPort := flags.Int("local-port", defaultPort, "loopback port for the MCP client")
	remotePort := flags.Int("remote-port", defaultPort, "port advertised by the peer")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *addressFile == "" || !validPort(*localPort) || !validPort(*remotePort) {
		return fmt.Errorf("forward requires -address-file and valid ports")
	}
	body, err := os.ReadFile(*addressFile)
	if err != nil {
		return err
	}
	address := strings.TrimSpace(string(body))
	ad := adapter.NewReal()
	if _, err := ad.ParseAddr(address); err != nil {
		return fmt.Errorf("address file must contain a valid Tailcat address")
	}
	events, err := ad.StartReconnectingForward(ctx, "mcp", address, adapter.PortMapping{
		LocalPort: uint16(*localPort), RemotePort: uint16(*remotePort),
	})
	if err != nil {
		return err
	}
	return waitTunnel(ctx, events, nil, func(local string) error {
		log.Printf("MCP forward listening at http://%s%s", local, mcpendpoint.Path)
		return nil
	})
}

func waitTunnel(ctx context.Context, events <-chan adapter.Event, webErrors <-chan error, ready func(string) error) error {
	started := false
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-webErrors:
			return err
		case event, ok := <-events:
			if !ok || event.Kind == adapter.EventClosed {
				if ctx.Err() != nil {
					return nil
				}
				return fmt.Errorf("Tailcat tunnel closed")
			}
			switch event.Kind {
			case adapter.EventReady:
				if err := ready(event.Address); err != nil {
					return err
				}
				started = true
			case adapter.EventError:
				if !started {
					return fmt.Errorf("Tailcat startup: %s", event.Err)
				}
				log.Printf("Tailcat forwarding error: %s", event.Err)
			}
		}
	}
}

func validPort(port int) bool {
	return port > 0 && port <= 65535
}

func readIdentity(ad *adapter.Real, path string) (string, error) {
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ad.GeneratePrivateKeyJSON()
	}
	return string(body), err
}

func writePrivate(path, contents string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".mcp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.WriteString(contents)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
