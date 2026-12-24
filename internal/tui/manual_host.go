package tui

import (
	"fmt"
	"net"
	"os"
	"os/user"
	"strconv"
	"strings"

	"github.com/spance/intun/internal/config"
)

func parseManualSSHHost(value string) (config.Host, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return config.Host{}, fmt.Errorf("SSH destination is required")
	}
	username := ""
	address := value
	if at := strings.LastIndex(address, "@"); at >= 0 {
		username = strings.TrimSpace(address[:at])
		address = strings.TrimSpace(address[at+1:])
		if username == "" {
			return config.Host{}, fmt.Errorf("SSH username is required before @")
		}
	}
	host, port, err := splitSSHAddress(address)
	if err != nil {
		return config.Host{}, err
	}
	if username == "" {
		username = localUsername()
	}
	if username == "" {
		return config.Host{}, fmt.Errorf("SSH username is required")
	}
	return config.Host{
		Name:     host,
		Hostname: host,
		User:     username,
		Port:     port,
	}, nil
}

func splitSSHAddress(address string) (string, string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", "", fmt.Errorf("SSH host is required")
	}
	host := address
	port := "22"
	switch {
	case strings.HasPrefix(address, "[") && strings.HasSuffix(address, "]"):
		host = strings.TrimSuffix(strings.TrimPrefix(address, "["), "]")
	case strings.HasPrefix(address, "["):
		var err error
		host, port, err = net.SplitHostPort(address)
		if err != nil {
			return "", "", fmt.Errorf("invalid SSH address %q: %w", address, err)
		}
	case strings.Count(address, ":") == 1:
		var err error
		host, port, err = net.SplitHostPort(address)
		if err != nil {
			return "", "", fmt.Errorf("invalid SSH address %q: %w", address, err)
		}
	case strings.Count(address, ":") > 1:
		if net.ParseIP(address) == nil {
			return "", "", fmt.Errorf("IPv6 addresses with a port must use [host]:port")
		}
	}
	if strings.TrimSpace(host) == "" {
		return "", "", fmt.Errorf("SSH host is required")
	}
	parsedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil || parsedPort == 0 {
		return "", "", fmt.Errorf("invalid SSH port %q", port)
	}
	return host, strconv.FormatUint(parsedPort, 10), nil
}

func localUsername() string {
	if current, err := user.Current(); err == nil && current.Username != "" {
		return current.Username
	}
	if value := os.Getenv("USER"); value != "" {
		return value
	}
	return os.Getenv("LOGNAME")
}
