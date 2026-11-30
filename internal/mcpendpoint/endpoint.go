package mcpendpoint

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/mushroom11s/tailcat-box/internal/sysinfo"
)

const Path = "/mcp"

type nodeStatus struct {
	Node    string    `json:"node"`
	OS      string    `json:"os"`
	TimeUTC time.Time `json:"time_utc"`
}

type serviceInput struct {
	Name string `json:"name" jsonschema:"Exact systemd service name from the tool description"`
}

type serviceStatus struct {
	Name   string `json:"name"`
	Load   string `json:"load_state"`
	Active string `json:"active_state"`
	Sub    string `json:"sub_state"`
}

var serviceName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.@:-]{0,246}\.service$`)

// New exposes only the tools configured by the endpoint operator.
func New(token, node string, units []string) (http.Handler, error) {
	secret, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(secret) < 32 {
		return nil, fmt.Errorf("token must contain at least 32 random bytes encoded as base64url without padding")
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "tailcat-box-mcp", Version: "0.1.0"}, nil)
	closedWorld := false
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &closedWorld}
	mcp.AddTool(server, &mcp.Tool{
		Name: "node_status", Description: "Read this Tailcat node's label, operating system, and current UTC time.",
		Annotations: readOnly,
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, nodeStatus, error) {
		return nil, nodeStatus{Node: node, OS: sysinfo.OSVersion(), TimeUTC: time.Now().UTC()}, nil
	})
	if len(units) > 0 {
		if err := addServiceTool(server, readOnly, units); err != nil {
			return nil, err
		}
	}
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != Path {
			http.NotFound(w, r)
			return
		}
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if len(r.Header.Values("Origin")) > 0 || (host != "127.0.0.1" && !strings.EqualFold(host, "localhost")) {
			http.Error(w, "invalid origin or host", http.StatusForbidden)
			return
		}
		auth := r.Header.Values("Authorization")
		if len(auth) != 1 || subtle.ConstantTimeCompare([]byte(auth[0]), expected) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "bearer token required", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		handler.ServeHTTP(w, r)
	}), nil
}

func addServiceTool(server *mcp.Server, readOnly *mcp.ToolAnnotations, units []string) error {
	allowed := make(map[string]bool, len(units))
	for _, unit := range units {
		if !serviceName.MatchString(unit) {
			return fmt.Errorf("invalid systemd service name %q", unit)
		}
		allowed[unit] = true
	}
	systemctl, err := exec.LookPath("systemctl")
	if runtime.GOOS != "linux" || err != nil {
		return fmt.Errorf("configured service checks require Linux with systemctl")
	}
	mcp.AddTool(server, &mcp.Tool{
		Name: "service_status", Description: "Read load, active, and sub-state for one systemd service. Allowed names: " + strings.Join(units, ", "),
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input serviceInput) (*mcp.CallToolResult, serviceStatus, error) {
		if !allowed[input.Name] {
			return nil, serviceStatus{}, fmt.Errorf("service is not in the configured allowlist")
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, systemctl, "--no-pager", "show",
			"--property=LoadState,ActiveState,SubState", "--", input.Name).Output()
		if err != nil {
			return nil, serviceStatus{}, fmt.Errorf("could not read systemd service status: %w", err)
		}
		states := make(map[string]string, 3)
		for line := range strings.SplitSeq(string(out), "\n") {
			key, value, ok := strings.Cut(line, "=")
			if ok {
				states[key] = value
			}
		}
		return nil, serviceStatus{
			Name: input.Name, Load: states["LoadState"], Active: states["ActiveState"], Sub: states["SubState"],
		}, nil
	})
	return nil
}
