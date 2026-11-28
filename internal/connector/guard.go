package connector

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/linkcheck"
)

// AllowPrivateVar, set to "on", lets connectors reach addresses in the
// server's own network: a source inside the organisation (ADR-0127). It
// is the operator's decision, so it comes from the environment, not from
// the settings an administrator changes in the UI.
const AllowPrivateVar = "OT_CONNECTOR_ALLOW_PRIVATE"

// ErrPrivateAddress is a source whose address is not on the public
// internet, while connectors may reach only public ones.
var ErrPrivateAddress = errors.New("connector: the source's address is not public")

// guard checks the address of every request a connector makes,
// redirects included, before it is sent: a name must resolve to public
// addresses only (linkcheck.Public, as for webhooks, ADR-0062). A
// transport it stands before also connects only to addresses it checked
// itself (connectChecked). Requests
// still go through the proxy the environment names, as an organisation's
// network may require; a name the server cannot resolve itself is then
// left to the proxy.
type guard struct {
	next   http.RoundTripper
	lookup func(ctx context.Context, host string) ([]netip.Addr, error)
	proxy  func(*http.Request) bool
	// allow is the variable that lets requests reach the own network,
	// named in a refusal.
	allow string
}

func (g guard) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Hostname()
	addrs := []netip.Addr{}
	if a, err := netip.ParseAddr(host); err == nil {
		addrs = append(addrs, a)
	} else {
		// A host that ends in a number is an address in another spelling
		// — 127.1, 2130706433, 0x7f.0.0.1 — which this server does not
		// read as one but a proxy may. It is not left to the proxy.
		if endsInNumber(host) {
			return nil, fmt.Errorf("%w: %s is an address in a spelling that is not taken; write it as four numbers, or as a name", ErrPrivateAddress, host)
		}
		found, err := g.lookup(req.Context(), host)
		switch {
		case err != nil && g.proxy(req):
			return g.next.RoundTrip(req)
		case err != nil:
			return nil, err
		}
		addrs = found
	}
	for _, a := range addrs {
		if !linkcheck.Public(a) {
			return nil, fmt.Errorf("%w: %s is %s; set %s=on to allow sources in the server's own network", ErrPrivateAddress, host, a, cmp.Or(g.allow, AllowPrivateVar))
		}
	}
	return g.next.RoundTrip(req)
}

// endsInNumber reports whether a host's last label is a number, decimal
// or hexadecimal (0x…): what a URL parser of a browser, and the address
// functions of many programs, read as an IPv4 address whatever stands
// before it. A name's last label, a top-level domain, is never a number.
func endsInNumber(host string) bool {
	host = strings.TrimSuffix(host, ".")
	last := host[strings.LastIndexByte(host, '.')+1:]
	if last == "" {
		return false
	}
	if rest, ok := strings.CutPrefix(strings.ToLower(last), "0x"); ok {
		return strings.Trim(rest, "0123456789abcdef") == ""
	}
	return strings.Trim(last, "0123456789") == ""
}

// PublicOnly keeps next to public addresses as a connector's requests are
// kept: a refusal is ErrPrivateAddress. Process engines are kept so too
// (ADR-0129).
func PublicOnly(next http.RoundTripper) http.RoundTripper {
	return PublicOnlyUnless(next, AllowPrivateVar)
}

// PublicOnlyUnless keeps next to public addresses as PublicOnly does; a
// refusal names variable as the one that allows the own network, as
// OT_CALENDAR_ALLOW_PRIVATE does for people's calendars (ADR-0174).
func PublicOnlyUnless(next http.RoundTripper, variable string) http.RoundTripper {
	if t, ok := next.(*http.Transport); ok {
		next = connectChecked(t, resolveHost, proxyAddrs(os.Getenv), cmp.Or(variable, AllowPrivateVar))
	}
	return guard{next: next, lookup: resolveHost, proxy: viaProxy, allow: variable}
}

func resolveHost(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// connectChecked makes a transport connect only to the addresses it has
// checked itself. The guard looks a name up before a request is sent, and
// a transport left to itself looks it up again to connect: a name that
// answers a public address first and another one next would be checked
// with the one and reached at the other. So the name is resolved once
// here, every address must be public, and the connection goes to one of
// those addresses, not to the name.
//
// A connection to the environment's proxy is left alone: the proxy may
// well stand in the server's own network, and it resolves the source's
// name itself; there the guard's look before the request is what can be
// checked.
func connectChecked(t *http.Transport, lookup func(context.Context, string) ([]netip.Addr, error), proxies map[string]bool, allow string) *http.Transport {
	t = t.Clone()
	dial := t.DialContext
	if dial == nil {
		dial = (&net.Dialer{Timeout: 30 * time.Second}).DialContext
	}
	t.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if proxies[address] {
			return dial(ctx, network, address)
		}
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		var addrs []netip.Addr
		if a, err := netip.ParseAddr(host); err == nil {
			addrs = []netip.Addr{a}
		} else if addrs, err = lookup(ctx, host); err != nil {
			return nil, err
		}
		for _, a := range addrs {
			if !linkcheck.Public(a.Unmap()) {
				return nil, fmt.Errorf("%w: %s is %s; set %s=on to allow sources in the server's own network", ErrPrivateAddress, host, a, allow)
			}
		}
		err = fmt.Errorf("connector: %s has no address", host)
		for _, a := range addrs {
			var conn net.Conn
			if conn, err = dial(ctx, network, net.JoinHostPort(a.Unmap().String(), port)); err == nil {
				return conn, nil
			}
		}
		return nil, err
	}
	return t
}

// proxyAddrs are the addresses of the proxies the environment names, as
// host:port: what a transport connects to in place of a source.
func proxyAddrs(getenv func(string) string) map[string]bool {
	out := map[string]bool{}
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			continue
		}
		if !strings.Contains(v, "://") {
			v = "http://" + v // as net/http reads a proxy named without a scheme
		}
		u, err := url.Parse(v)
		if err != nil || u.Hostname() == "" {
			continue
		}
		port := u.Port()
		if port == "" {
			port = map[string]string{"https": "443", "socks5": "1080", "socks5h": "1080"}[u.Scheme]
			if port == "" {
				port = "80"
			}
		}
		out[net.JoinHostPort(u.Hostname(), port)] = true
	}
	return out
}

// httpClient is the client a connector reaches its source with: through
// the environment's proxy, with timeouts, and kept to public addresses
// unless AllowPrivateVar allows others.
func (r *Runner) httpClient() *http.Client {
	var transport http.RoundTripper = &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout: 30 * time.Second,
		IdleConnTimeout:     30 * time.Second,
	}
	if r.getenv(AllowPrivateVar) != "on" {
		transport = PublicOnly(transport)
	}
	return &http.Client{Timeout: 2 * time.Minute, Transport: transport}
}

// viaProxy reports whether the environment sends a request through a proxy.
func viaProxy(req *http.Request) bool {
	u, err := http.ProxyFromEnvironment(req)
	return err == nil && u != nil
}
