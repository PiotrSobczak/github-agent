package kasapp

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/grpctool"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/logz"
	"gitlab.com/gitlab-org/cluster-integration/gitlab-agent/v17/internal/tool/nettool"
)

const (
	envVarOwnPrivateAPIURL    = "OWN_PRIVATE_API_URL"
	envVarOwnPrivateAPICIDRs  = "OWN_PRIVATE_API_CIDR"
	envVarOwnPrivateAPIScheme = "OWN_PRIVATE_API_SCHEME"
	envVarOwnPrivateAPIPort   = "OWN_PRIVATE_API_PORT"
	envVarOwnPrivateAPIHost   = "OWN_PRIVATE_API_HOST"
)

type privateAPIServerURL struct {
	log            *slog.Logger
	interfaceAddrs func() ([]net.Addr, error)
	resolve        nettool.LookupIPAddr
}

func (ou *privateAPIServerURL) constructFromEnvironment(ctx context.Context, listenNetwork, listenAddress string, isTLS bool) (grpctool.URLTarget, string, error) {
	ownMultiURL, err := ou.construct(
		ctx,
		os.Getenv(envVarOwnPrivateAPIURL),
		os.Getenv(envVarOwnPrivateAPICIDRs),
		os.Getenv(envVarOwnPrivateAPIScheme),
		os.Getenv(envVarOwnPrivateAPIPort),
		listenNetwork,
		listenAddress,
		isTLS,
	)
	if err != nil {
		return "", "", err
	}
	ownHost := os.Getenv(envVarOwnPrivateAPIHost)
	return grpctool.URLTarget(ownMultiURL), ownHost, nil
}

func (ou *privateAPIServerURL) construct(ctx context.Context, ownURL, ownCIDRs, ownScheme, ownPort, listenNetwork, listenAddress string, isTLS bool) (string, error) {
	u, err := ou.constructOwnURLInternal(ctx, ownURL, ownCIDRs, ownScheme, ownPort, listenNetwork, listenAddress, isTLS)
	if err != nil {
		return "", err
	}
	for _, addr := range u.Addresses() {
		if !isAcceptableAddr(addr) {
			ou.log.Warn("Own private API multi URL contains a loopback or a link-local IP address(es). "+
				"It's fine to use it if you are running a single kas replica. "+
				"However, if you are running multiple kas replicas, they will likely not work correctly. "+
				"See https://docs.gitlab.com/ee/administration/clusters/kas.html#enable-on-multiple-nodes for more information",
				logz.URL(ownURL),
			)
			break
		}
	}
	return u.String(), err
}

func (ou *privateAPIServerURL) constructOwnURLInternal(ctx context.Context,
	ownURL, ownCIDRs, ownScheme, ownPort, listenNetwork, listenAddress string, isTLS bool) (nettool.MultiURL, error) {

	if ownURL != "" {
		if ownCIDRs != "" {
			return nettool.MultiURL{}, fmt.Errorf("either %s or %s should be specified, not both", envVarOwnPrivateAPIURL, envVarOwnPrivateAPICIDRs)
		}
		return ou.detectURLFromEnvVar(ctx, ownURL)
	}

	// Determine port. 0 means not set
	port, err := detectOwnPort(ownPort)
	if err != nil {
		return nettool.MultiURL{}, err
	}

	// Determine scheme
	scheme, err := detectOwnScheme(ownScheme, isTLS)
	if err != nil {
		return nettool.MultiURL{}, err
	}

	if ownCIDRs != "" {
		return ou.detectURLByCIDRs(ownCIDRs, scheme, port, listenNetwork, listenAddress)
	}

	return ou.detectURLFromListenAddress(ctx, scheme, port, listenNetwork, listenAddress)
}

func (ou *privateAPIServerURL) detectURLFromEnvVar(ctx context.Context, ownURL string) (nettool.MultiURL, error) {
	u, err := nettool.ParseURL(ctx, ownURL, ou.resolve)
	if err != nil {
		return nettool.MultiURL{}, fmt.Errorf("failed to parse %s %s: %w", envVarOwnPrivateAPIURL, ownURL, err)
	}
	return u, err
}

func (ou *privateAPIServerURL) detectURLByCIDRs(ownCIDRs, scheme string, port uint16, listenNetwork, listenAddress string) (nettool.MultiURL, error) {
	addrs, err := ou.interfaceAddrs()
	if err != nil {
		return nettool.MultiURL{}, fmt.Errorf("net.InterfaceAddrs(): %w", err)
	}

	var foundIPs []netip.Addr

	for _, ownCIDR := range strings.Split(ownCIDRs, ",") {
		_, ipNet, err := net.ParseCIDR(ownCIDR)
		if err != nil {
			return nettool.MultiURL{}, fmt.Errorf("failed to parse %s environment variable: %w", envVarOwnPrivateAPICIDRs, err)
		}
		for _, addr := range addrs {
			addrIP, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			if !ipNet.Contains(addrIP.IP) {
				continue
			}
			ip, valid := nettool.IP2Addr(addrIP.IP)
			if !valid {
				// this shouldn't ever happen
				return nettool.MultiURL{}, fmt.Errorf("error parsing IP address %s", addrIP.IP)
			}
			foundIPs = append(foundIPs, ip)
		}
	}
	if len(foundIPs) == 0 {
		return nettool.MultiURL{}, fmt.Errorf("no IPs matched CIDR(s) specified in the %s environment variable", envVarOwnPrivateAPICIDRs)
	}
	if port == 0 { // not specified, use port from listener
		switch listenNetwork {
		case "tcp", "tcp4", "tcp6": // assume listenAddress is a ip:port or name:port
			_, listenPort, err := net.SplitHostPort(listenAddress)
			if err != nil {
				return nettool.MultiURL{}, fmt.Errorf("listener address: %w", err)
			}
			port, err = parsePort(listenPort)
			if err != nil {
				return nettool.MultiURL{}, fmt.Errorf("listener address port: %w", err)
			}
		//case "unix": We don't handle unix scheme here because we got OWN_PRIVATE_API_CIDR and hence presumably
		// user wants to use network, not unix socket.
		default:
			return nettool.MultiURL{}, fmt.Errorf("cannot determine port. Specify %s", envVarOwnPrivateAPIPort)
		}
	}
	return nettool.NewMultiURL(scheme, foundIPs, port), nil
}

func (ou *privateAPIServerURL) detectURLFromListenAddress(ctx context.Context,
	scheme string, port uint16, listenNetwork, listenAddress string) (nettool.MultiURL, error) {
	switch listenNetwork {
	case "tcp", "tcp4", "tcp6": // assume listenAddress is a ip:port or name:port
		listenHost, listenPort, err := net.SplitHostPort(listenAddress)
		if err != nil {
			return nettool.MultiURL{}, fmt.Errorf("listener address: %w", err)
		}
		if port == 0 {
			// parse listenPort
			port, err = parsePort(listenPort)
			if err != nil {
				return nettool.MultiURL{}, fmt.Errorf("listener address port: %w", err)
			}
		}
		if listenHost == "" { // all IPs
			lTCP := listenNetwork == "tcp"
			return ou.multiURLForInterfaceIPs(scheme, port, lTCP || listenNetwork == "tcp4", lTCP || listenNetwork == "tcp6")
		}
		ip, err := netip.ParseAddr(listenHost)
		if err != nil { // not an IP. Maybe a hostname?
			return nettool.MultiURLFromURL(ctx, &url.URL{
				Scheme: scheme,
				Host:   net.JoinHostPort(listenHost, strconv.FormatUint(uint64(port), 10)),
			}, ou.resolve)
		}
		if ip.Zone() != "" {
			return nettool.MultiURL{}, fmt.Errorf(
				"cannot determine URL. Please set %s or %s environment variable or change private API listen address to listen on all interfaces (currently set to %q)",
				envVarOwnPrivateAPIURL, envVarOwnPrivateAPICIDRs, listenAddress)
		}
		if ip.IsUnspecified() { // all v4 or v6 IPs - '0.0.0.0' or '::'
			lTCP := listenNetwork == "tcp"
			return ou.multiURLForInterfaceIPs(scheme, port, lTCP || listenNetwork == "tcp4", lTCP || listenNetwork == "tcp6")
		}
		return nettool.NewMultiURL(scheme, []netip.Addr{ip}, port), nil
	default:
		return nettool.MultiURL{}, fmt.Errorf("unsupported network type specified in the listener config: %s", listenNetwork)
	}
}

func (ou *privateAPIServerURL) multiURLForInterfaceIPs(scheme string, port uint16, addV4, addV6 bool) (nettool.MultiURL, error) {
	addrs, err := ou.interfaceAddrs()
	if err != nil {
		return nettool.MultiURL{}, fmt.Errorf("net.InterfaceAddrs(): %w", err)
	}
	var preferredIPs []netip.Addr
	for _, addr := range addrs {
		addrIP, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip, valid := nettool.IP2Addr(addrIP.IP)
		if !valid {
			// this shouldn't ever happen
			return nettool.MultiURL{}, fmt.Errorf("error parsing IP address %s", addrIP.IP)
		}
		if !isAcceptableAddr(ip) {
			// We assume link-local and loopback addresses are never used in production in multi-node kas setup.
			// If you want to use them (e.g. in a development setup), explicitly set OWN_PRIVATE_API_URL.
			// We could allow such addresses to simplify development setup, but that may lead to
			// kas not detecting misconfiguration when run in a bad production environment
			// (without a proper IP address).
			continue
		}
		if (addV4 && ip.Is4()) || (addV6 && ip.Is6()) {
			preferredIPs = append(preferredIPs, ip)
		}
	}
	if len(preferredIPs) == 0 {
		return nettool.MultiURL{}, fmt.Errorf("cannot determine URL - no matching network interfaces found. Please set %s environment variable", envVarOwnPrivateAPIURL)
	}
	return nettool.NewMultiURL(scheme, preferredIPs, port), nil
}

func detectOwnScheme(ownScheme string, isTLS bool) (string, error) {
	switch ownScheme {
	case "grpc", "grpcs":
		return ownScheme, nil
	case "":
		if isTLS {
			return "grpcs", nil
		}
		return "grpc", nil
	default:
		return "", fmt.Errorf("%s environment variable should be either grpc or grpcs, got: %s", envVarOwnPrivateAPIScheme, ownScheme)
	}
}

func detectOwnPort(ownPort string) (uint16, error) {
	if ownPort == "" {
		return 0, nil
	}
	port, err := parsePort(ownPort)
	if err != nil {
		return 0, fmt.Errorf("error parsing %s environment variable: %w", envVarOwnPrivateAPIPort, err)
	}
	return port, nil
}

func isAcceptableAddr(addr netip.Addr) bool {
	return !addr.IsLoopback() && !addr.IsLinkLocalUnicast()
}

func parsePort(portStr string) (uint16, error) {
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("parsing port: %w", err)
	}
	if port == 0 {
		return 0, fmt.Errorf("invalid port: %d", port)
	}
	return uint16(port), nil
}
