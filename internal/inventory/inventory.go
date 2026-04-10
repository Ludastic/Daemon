package inventory

import (
	"bufio"
	"context"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func Collect(ctx context.Context) map[string]any {
	hostname, _ := os.Hostname()
	fqdn := hostname
	if out, err := exec.CommandContext(ctx, "hostname", "-f").Output(); err == nil {
		fqdn = strings.TrimSpace(string(out))
	}

	osName, osVersion := readOSRelease()
	kernelVersion := ""
	if out, err := exec.CommandContext(ctx, "uname", "-r").Output(); err == nil {
		kernelVersion = strings.TrimSpace(string(out))
	}
	architecture := runtime.GOARCH
	if out, err := exec.CommandContext(ctx, "uname", "-m").Output(); err == nil {
		architecture = strings.TrimSpace(string(out))
	}

	return map[string]any{
		"hostname":       hostname,
		"fqdn":           fqdn,
		"os_name":        osName,
		"os_version":     osVersion,
		"kernel_version": kernelVersion,
		"architecture":   architecture,
		"ip_addresses":   collectIPs(),
		"collected_at":   time.Now().UTC().Format(time.RFC3339),
	}
}

func readOSRelease() (string, string) {
	file, err := os.Open("/etc/os-release")
	if err != nil {
		return runtime.GOOS, ""
	}
	defer file.Close()

	name := runtime.GOOS
	version := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "NAME=") && name == runtime.GOOS {
			name = strings.Trim(line[5:], `"`)
		}
		if strings.HasPrefix(line, "VERSION_ID=") {
			version = strings.Trim(line[11:], `"`)
		}
	}
	return name, version
}

func collectIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	var ips []string
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err != nil || ip.IsLoopback() {
				continue
			}
			ips = append(ips, ip.String())
		}
	}
	return ips
}
