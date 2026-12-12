package ports

import (
	"bufio"
	"bytes"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

type Forward struct {
	Local  int
	Remote int
}

func (f Forward) String() string {
	if f.Local == f.Remote {
		return strconv.Itoa(f.Local)
	}
	return fmt.Sprintf("%d:%d", f.Local, f.Remote)
}

func ParseForward(spec string) (Forward, error) {
	local, remote, found := strings.Cut(spec, ":")
	if !found {
		remote = local
	}
	l, err := parsePort(local)
	if err != nil {
		return Forward{}, fmt.Errorf("invalid forward %q: %w", spec, err)
	}
	r, err := parsePort(remote)
	if err != nil {
		return Forward{}, fmt.Errorf("invalid forward %q: %w", spec, err)
	}
	return Forward{Local: l, Remote: r}, nil
}

func ParseListening(output []byte, minPort int) map[int]bool {
	listening := map[int]bool{}
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 || !slices.Contains(fields, "LISTEN") {
			continue
		}
		host, portStr, found := cutPort(fields[3])
		if !found {
			continue
		}
		port, err := parsePort(portStr)
		if err != nil || port < minPort || !reachableFromLocalhost(host) {
			continue
		}
		listening[port] = true
	}
	return listening
}

var localhostAddrs = []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.IPv6Loopback()}

func reachableFromLocalhost(host string) bool {
	host, _, _ = strings.Cut(strings.Trim(host, "[]"), "%")
	if host == "*" {
		return true
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	return ip.IsUnspecified() || slices.Contains(localhostAddrs, ip)
}

func cutPort(addr string) (host, port string, found bool) {
	i := strings.LastIndexAny(addr, ":.")
	if i < 0 {
		return addr, "", false
	}
	return addr[:i], addr[i+1:], true
}

func Diff(old, current map[int]bool) (added, removed []int) {
	for p := range current {
		if !old[p] {
			added = append(added, p)
		}
	}
	for p := range old {
		if !current[p] {
			removed = append(removed, p)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)
	return added, removed
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("port must be 1-65535, got %q", s)
	}
	return p, nil
}
