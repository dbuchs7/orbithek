package connector

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

// TestAGuardedTransportConnectsOnlyToWhatItChecked: the guard looks a name
// up before a request is sent; a transport left to itself would look it up
// again to connect. A name that answers a public address to the one look
// and a private one to the next must not be reached at the private one:
// the transport resolves once, checks every address, and connects to an
// address it checked, never to the name.
func TestAGuardedTransportConnectsOnlyToWhatItChecked(t *testing.T) {
	var dialed []string
	base := &http.Transport{DialContext: func(_ context.Context, _, address string) (net.Conn, error) {
		dialed = append(dialed, address)
		return nil, errors.New("not connected in this test")
	}}
	answers := map[string][]string{
		"source.example":   {"203.0.114.7", "2001:4860::1"},
		"rebound.example":  {"203.0.114.7", "10.0.0.3"},
		"intranet.example": {"192.168.1.10"},
		"mapped.example":   {"::ffff:127.0.0.1"},
	}
	lookups := 0
	lookup := func(_ context.Context, host string) ([]netip.Addr, error) {
		lookups++
		var out []netip.Addr
		for _, a := range answers[host] {
			out = append(out, netip.MustParseAddr(a))
		}
		if out == nil {
			return nil, errors.New("no such host")
		}
		return out, nil
	}
	tr := connectChecked(base, lookup, map[string]bool{"proxy.internal:3128": true}, "OT_TEST_ALLOW")
	if base.DialContext == nil || tr == base {
		t.Fatal("the transport given was changed, not a copy")
	}
	dial := func(address string) error {
		dialed = nil
		_, err := tr.DialContext(context.Background(), "tcp", address)
		return err
	}

	// Public: every checked address is tried in turn, by its number.
	if err := dial("source.example:443"); err == nil || errors.Is(err, ErrPrivateAddress) {
		t.Fatalf("a public name: %v", err)
	}
	if strings.Join(dialed, " ") != "203.0.114.7:443 [2001:4860::1]:443" {
		t.Errorf("a public name is connected to at %v, want its checked addresses and never its name", dialed)
	}
	// One private address among the answers refuses the name whole.
	for _, address := range []string{"rebound.example:443", "intranet.example:80", "mapped.example:80", "127.0.0.1:8080", "[::1]:80", "169.254.169.254:80"} {
		err := dial(address)
		if !errors.Is(err, ErrPrivateAddress) || !strings.Contains(err.Error(), "OT_TEST_ALLOW") {
			t.Errorf("%s: %v, want a refusal that names the variable", address, err)
		}
		if len(dialed) != 0 {
			t.Errorf("%s was connected to at %v", address, dialed)
		}
	}
	if err := dial("unknown.example:443"); err == nil || errors.Is(err, ErrPrivateAddress) || len(dialed) != 0 {
		t.Errorf("a name nobody knows: %v, dialed %v", err, dialed)
	}
	// The environment's proxy is connected to as it is named, unchecked:
	// it may stand in the own network.
	before := lookups
	_ = dial("proxy.internal:3128")
	if strings.Join(dialed, " ") != "proxy.internal:3128" || lookups != before {
		t.Errorf("the proxy: dialed %v after %d lookups", dialed, lookups-before)
	}
}

// TestTheGuardKeepsARealTransportFromTheOwnNetwork goes through the whole
// transport: a server on the loopback address is not reached, by number or
// by a name that resolves there.
func TestTheGuardKeepsARealTransportFromTheOwnNetwork(t *testing.T) {
	reached := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	client := &http.Client{Transport: PublicOnlyUnless(&http.Transport{}, "OT_TEST_ALLOW")}
	for _, target := range []string{srv.URL, "http://localhost:" + u.Port() + "/"} {
		_, err := client.Get(target)
		if !errors.Is(err, ErrPrivateAddress) {
			t.Errorf("%s: %v, want ErrPrivateAddress", target, err)
		}
	}
	if reached {
		t.Error("the server in the own network was reached")
	}
}

func TestProxyAddrs(t *testing.T) {
	env := map[string]string{
		"HTTP_PROXY":  "http://proxy.internal:3128",
		"https_proxy": "proxy.internal",
		"HTTPS_PROXY": "https://user:secret@secure.internal",
		"http_proxy":  "://",
	}
	got := proxyAddrs(func(k string) string { return env[k] })
	for _, want := range []string{"proxy.internal:3128", "proxy.internal:80", "secure.internal:443"} {
		if !got[want] {
			t.Errorf("%s is missing from %v", want, got)
		}
	}
	if len(got) != 3 {
		t.Errorf("proxies %v", got)
	}
	if len(proxyAddrs(func(string) string { return "" })) != 0 {
		t.Error("no proxy named, yet some found")
	}
}

// TestAnAddressInAnotherSpellingIsNotLeftToTheProxy: a host such as 127.1
// or 2130706433 is no address to this server and no name its resolver
// knows, so with a proxy in the environment it was handed to the proxy —
// which may well read it as the loopback address. Such a host is refused.
func TestAnAddressInAnotherSpellingIsNotLeftToTheProxy(t *testing.T) {
	asked := 0
	next := roundTripFunc(func(*http.Request) (*http.Response, error) {
		asked++
		return nil, errors.New("not sent in this test")
	})
	nobody := func(context.Context, string) ([]netip.Addr, error) { return nil, errors.New("no such host") }
	g := guard{next: next, lookup: nobody, proxy: func(*http.Request) bool { return true }}
	for _, host := range []string{"127.1", "2130706433", "0x7f.0.0.1", "0x7f000001", "0177.0.0.1", "10.0.0.1.", "a.b.3232235777"} {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		if _, err := g.RoundTrip(req); !errors.Is(err, ErrPrivateAddress) {
			t.Errorf("%s: %v, want it refused", host, err)
		}
	}
	if asked != 0 {
		t.Errorf("%d requests were handed on", asked)
	}
	// A name only the proxy knows is still left to it.
	for _, host := range []string{"intranet-source", "source.example", "v2.api.example", "x1.example.com"} {
		before := asked
		_, _ = g.RoundTrip(httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil))
		if asked != before+1 {
			t.Errorf("%s was not left to the proxy", host)
		}
	}
	for host, want := range map[string]bool{"127.1": true, "example.com": false, "example.com.": false, "0x": true, "1e3": false, "": false, "a.0xzz": false} {
		if endsInNumber(host) != want {
			t.Errorf("endsInNumber(%q) = %v", host, !want)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
