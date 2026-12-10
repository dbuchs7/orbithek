package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	_ "time/tzdata" // TestNextAt reads Europe/Zurich wherever it runs

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/backup"
	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/certs"
	"github.com/dbuchs7/orbithek/internal/certs/certstest"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/storage"
	"github.com/dbuchs7/orbithek/internal/wal"
	"github.com/dbuchs7/orbithek/internal/whiteboard"
)

func runCmd(t *testing.T, ctx context.Context, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(ctx, args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestUsage(t *testing.T) {
	cases := []struct {
		args []string
		code int
	}{
		{nil, 2},
		{[]string{"bogus"}, 2},
		{[]string{"help"}, 0},
		{[]string{"serve", "-h"}, 0},
		{[]string{"serve", "-nope"}, 2},
		{[]string{"healthcheck", "-nope"}, 2},
		{[]string{"check", "-nope"}, 2},
	}
	for _, c := range cases {
		code, _, errOut := runCmd(t, context.Background(), c.args...)
		if code != c.code {
			t.Errorf("%v: exit %d, want %d (stderr %q)", c.args, code, c.code, errOut)
		}
		if c.code == 2 && !strings.Contains(errOut, "Usage") && !strings.Contains(errOut, "flag provided but not defined") {
			t.Errorf("%v: stderr %q does not explain the usage", c.args, errOut)
		}
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := runCmd(t, context.Background(), "version")
	if code != 0 || !strings.HasPrefix(out, "orbithek ") {
		t.Errorf("exit %d, output %q", code, out)
	}
}

// freePortLow and freePortHigh bound the ports freeAddr chooses from: below
// every common ephemeral range (Linux 32768–60999, macOS and Windows
// 49152–65535), from which the system hands out port 0 and the source
// ports of outgoing connections.
const (
	freePortLow  = 20000
	freePortHigh = 32768
)

// freePorts are the ports freeAddr has handed out in this run.
var freePorts = struct {
	sync.Mutex
	given map[int]bool
}{given: map[int]bool{}}

// freeAddr returns a loopback address with a port nobody listens on, for
// serve to bind. serve binds it only after freeAddr has let it go, so a
// port the system hands out could be taken in between by any process
// asking for port 0, such as the tests of another package running at the
// same time ("bind: address already in use"). freeAddr therefore chooses a
// port outside the ephemeral range, which the system hands to nobody
// unasked, and gives each port once per run.
func freeAddr(t *testing.T) string {
	t.Helper()
	freePorts.Lock()
	defer freePorts.Unlock()
	for range 1000 {
		port := freePortLow + rand.IntN(freePortHigh-freePortLow)
		if freePorts.given[port] {
			continue
		}
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			continue // taken by someone else
		}
		ln.Close()
		freePorts.given[port] = true
		return addr
	}
	t.Fatalf("no free port in [%d, %d)", freePortLow, freePortHigh)
	return ""
}

// TestServeAndHealthcheck runs the binary's two halves against each other:
// serve starts, healthcheck sees it, and serve stops cleanly on cancellation.
func TestServeAndHealthcheck(t *testing.T) {
	addr := freeAddr(t)
	dataDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var errOut bytes.Buffer
	go func() {
		done <- run(ctx, []string{"serve", "-addr", addr, "-data-dir", dataDir}, io.Discard, &errOut)
	}()

	url := "http://" + addr + "/healthz"
	// Start-up hashes the first administrator's password (PBKDF2, ADR-0027),
	// which takes seconds under the race detector on a busy runner. The test
	// asserts that the server comes up, not how fast.
	deadline := time.Now().Add(60 * time.Second)
	for {
		code, _, _ := runCmd(t, context.Background(), "healthcheck", "-url", url, "-timeout", "500ms")
		if code == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("healthcheck never succeeded against the running server")
		}
		select {
		case code := <-done:
			t.Fatalf("serve exited with %d before it answered:\n%s", code, errOut.String())
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("serve exited %d after cancellation, want 0", code)
		}
		if out := errOut.String(); !strings.Contains(out, "created the first administrator with a generated password") {
			t.Errorf("no administrator was set up:\n%s", out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop after cancellation")
	}
}

// waitHealthy runs healthcheck with args until the server started in the
// test answers; done yields serve's exit code should it stop first.
func waitHealthy(t *testing.T, done <-chan int, errOut *bytes.Buffer, args ...string) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		code, _, probeErr := runCmd(t, context.Background(), append([]string{"healthcheck", "-timeout", "500ms"}, args...)...)
		if code == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("healthcheck never succeeded against the running server: %s", probeErr)
		}
		select {
		case code := <-done:
			t.Fatalf("serve exited with %d before it answered:\n%s", code, errOut.String())
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestServeTerminatesTLS: with -tls-cert and -tls-key the server answers
// HTTPS itself, presents the certificate made for the name asked for, and
// the liveness probe, given the same certificate files, reaches it on the
// loopback address no certificate names (ADR-0242).
func TestServeTerminatesTLS(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	dir := t.TempDir()
	wikiCert, wikiKey := certstest.Write(t, dir, "wiki", "wiki.example.org")
	docsCert, docsKey := certstest.Write(t, dir, "docs", "docs.example.com")
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var errOut bytes.Buffer
	go func() {
		done <- run(ctx, []string{"serve", "-addr", addr, "-data-dir", t.TempDir(),
			"-tls-cert", wikiCert, "-tls-key", wikiKey, "-tls-cert", docsCert, "-tls-key", docsKey}, io.Discard, &errOut)
	}()
	url := "https://" + addr + "/healthz"
	waitHealthy(t, done, &errOut, "-url", url, "-tls-cert", wikiCert+","+docsCert)

	for name, certFile := range map[string]string{"wiki.example.org": wikiCert, "docs.example.com": docsCert} {
		leaves, err := certs.Leaves([]string{certFile})
		if err != nil {
			t.Fatal(err)
		}
		pool := x509.NewCertPool()
		pool.AddCert(leaves[0])
		client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: name},
		}}
		res, err := client.Get(url)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: status %s", name, res.Status)
		}
	}

	// The probe trusts the configured certificates, not the system's: without
	// the files it refuses the server, and in the clear it gets no answer.
	if code, _, _ := runCmd(t, context.Background(), "healthcheck", "-url", url, "-timeout", "2s"); code != 1 {
		t.Errorf("healthcheck without the certificate files: exit %d, want 1", code)
	}
	if code, _, _ := runCmd(t, context.Background(), "healthcheck", "-url", "http://"+addr+"/healthz", "-timeout", "2s"); code != 1 {
		t.Errorf("healthcheck in the clear: exit %d, want 1", code)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("serve exited %d after cancellation, want 0", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop after cancellation")
	}
	out := errOut.String()
	for _, want := range []string{"tls=true", "names=wiki.example.org", "names=docs.example.com"} {
		if !strings.Contains(out, want) {
			t.Errorf("the log lacks %q:\n%s", want, out)
		}
	}
}

// TestTLSFromTheEnvironment: OT_TLS_CERT and OT_TLS_KEY name the files where
// no flag does, which is how the container image is configured, and the
// liveness probe of the image, run without arguments, then asks over TLS on
// the port the image serves.
func TestTLSFromTheEnvironment(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	dir := t.TempDir()
	certFile, keyFile := certstest.Write(t, dir, "wiki", "wiki.example.org")
	t.Setenv("OT_TLS_CERT", certFile)
	t.Setenv("OT_TLS_KEY", keyFile)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var errOut bytes.Buffer
	addr := freeAddr(t)
	go func() {
		done <- run(ctx, []string{"serve", "-addr", addr, "-data-dir", t.TempDir()}, io.Discard, &errOut)
	}()
	waitHealthy(t, done, &errOut, "-url", "https://"+addr+"/healthz")
	cancel()
	if code := <-done; code != 0 {
		t.Errorf("serve exited %d after cancellation, want 0", code)
	}

	if got := probeURL("", true); got != "https://127.0.0.1:8080/healthz" {
		t.Errorf("the probe's address with certificates is %q", got)
	}
	if got := probeURL("", false); got != "http://127.0.0.1:8080/healthz" {
		t.Errorf("the probe's address without certificates is %q", got)
	}
	if got := probeURL("http://127.0.0.1:9/healthz", true); got != "http://127.0.0.1:9/healthz" {
		t.Errorf("a given address was replaced by %q", got)
	}

	// Flags replace the environment as a whole.
	other, otherKey := certstest.Write(t, dir, "other", "other.example.org")
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	code, _, out := runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir(), "-tls-cert", other, "-tls-key", otherKey)
	if code != 0 || !strings.Contains(out, "names=other.example.org") || strings.Contains(out, "names=wiki.example.org") {
		t.Errorf("flags beside the environment: exit %d, stderr %q", code, out)
	}
}

// TestRedirectAndTransportPolicy: beside its own TLS the server answers
// plain HTTP on -redirect-addr by sending readers to HTTPS, on the port of
// OT_PUBLIC_URL, and sends the transport policy of OT_HSTS_MAX_AGE over
// HTTPS (ADR-0243).
func TestRedirectAndTransportPolicy(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_HSTS_MAX_AGE", "300")
	t.Setenv("OT_PUBLIC_URL", "https://wiki.example.org:8443")
	dir := t.TempDir()
	certFile, keyFile := certstest.Write(t, dir, "wiki", "wiki.example.org")
	addr, plain := freeAddr(t), freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var errOut bytes.Buffer
	go func() {
		done <- run(ctx, []string{"serve", "-addr", addr, "-data-dir", t.TempDir(),
			"-tls-cert", certFile, "-tls-key", keyFile, "-redirect-addr", plain}, io.Discard, &errOut)
	}()
	waitHealthy(t, done, &errOut, "-url", "https://"+addr+"/healthz", "-tls-cert", certFile)

	noFollow := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest(http.MethodGet, "http://"+plain+"/a/b?x=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "wiki.example.org"
	res, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "https://wiki.example.org:8443/a/b?x=1" {
		t.Errorf("plain HTTP: status %s, Location %q", res.Status, res.Header.Get("Location"))
	}

	leaves, err := certs.Leaves([]string{certFile})
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaves[0])
	secure := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "wiki.example.org"},
	}}
	res, err = secure.Get("https://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if got := res.Header.Get("Strict-Transport-Security"); got != "max-age=300" {
		t.Errorf("transport policy over HTTPS: %q", got)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("serve exited %d after cancellation, want 0:\n%s", code, errOut.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not stop after cancellation")
	}
	if out := errOut.String(); !strings.Contains(out, "redirecting plain HTTP to HTTPS") {
		t.Errorf("the log does not name the redirect:\n%s", out)
	}
}

func TestRedirectAndTransportPolicyConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	dir := t.TempDir()
	certFile, keyFile := certstest.Write(t, dir, "wiki", "wiki.example.org")

	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir(), "-redirect-addr", freeAddr(t))
	if code != 2 || !strings.Contains(errOut, "-redirect-addr needs -tls-cert and -tls-key") {
		t.Errorf("a redirect without certificates: exit %d, stderr %q", code, errOut)
	}

	code, _, errOut = runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir(),
		"-tls-cert", certFile, "-tls-key", keyFile, "-redirect-addr", "256.0.0.1:1")
	if code != 1 || !strings.Contains(errOut, "cannot listen") {
		t.Errorf("an unusable redirect address: exit %d, stderr %q", code, errOut)
	}

	// OT_REDIRECT_ADDR names the address where no flag does.
	t.Setenv("OT_REDIRECT_ADDR", freeAddr(t))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir(), "-tls-cert", certFile, "-tls-key", keyFile)
	if code != 0 || !strings.Contains(errOut, "redirecting plain HTTP to HTTPS") {
		t.Errorf("the redirect from the environment: exit %d, stderr %q", code, errOut)
	}
	t.Setenv("OT_REDIRECT_ADDR", "")

	t.Setenv("OT_HSTS_MAX_AGE", "on")
	code, _, errOut = runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_HSTS_MAX_AGE is unusable") {
		t.Errorf("a transport policy that is no number: exit %d, stderr %q", code, errOut)
	}

	// A policy no request can receive is said so at the start.
	t.Setenv("OT_HSTS_MAX_AGE", "300")
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "OT_HSTS_MAX_AGE has no effect") {
		t.Errorf("a transport policy without HTTPS: exit %d, stderr %q", code, errOut)
	}
}

func TestHTTPSPort(t *testing.T) {
	for public, want := range map[string]string{
		"":                              "",
		"https://wiki.example.org":      "",
		"https://wiki.example.org:8443": "8443",
		"https://wiki.example.org:443/": "443",
		"http://wiki.example.org:8080":  "",
		"://bad":                        "",
	} {
		if got := httpsPort(public); got != want {
			t.Errorf("httpsPort(%q) = %q, want %q", public, got, want)
		}
	}
}

func TestTLSConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	dir := t.TempDir()
	certFile, keyFile := certstest.Write(t, dir, "wiki", "wiki.example.org")
	_, otherKey := certstest.Write(t, dir, "other", "other.example.org")
	for _, c := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"a certificate without a key", []string{"-tls-cert", certFile}, 2, "name a key for every certificate"},
		{"a key without a certificate", []string{"-tls-key", keyFile}, 2, "name a key for every certificate"},
		{"a key of another certificate", []string{"-tls-cert", certFile, "-tls-key", otherKey}, 1, "cannot serve TLS"},
		{"a missing file", []string{"-tls-cert", filepath.Join(dir, "none.crt"), "-tls-key", keyFile}, 1, "cannot serve TLS"},
	} {
		dataDir := filepath.Join(t.TempDir(), "data")
		args := append([]string{"serve", "-addr", freeAddr(t), "-data-dir", dataDir}, c.args...)
		code, _, errOut := runCmd(t, context.Background(), args...)
		if code != c.code || !strings.Contains(errOut, c.want) {
			t.Errorf("%s: exit %d, want %d; stderr %q lacks %q", c.name, code, c.code, errOut, c.want)
		}
		if _, err := os.Stat(dataDir); err == nil {
			t.Errorf("%s: the data directory was created before the certificates were refused", c.name)
		}
	}
	if code, _, errOut := runCmd(t, context.Background(), "healthcheck", "-url", "https://127.0.0.1:9/healthz", "-tls-cert", filepath.Join(dir, "none.crt")); code != 2 || !strings.Contains(errOut, "healthcheck:") {
		t.Errorf("healthcheck with a missing certificate file: exit %d, stderr %q", code, errOut)
	}
}

func TestServeFailsOnUnusableAddress(t *testing.T) {
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", "256.0.0.1:1", "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "cannot listen") {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
}

func TestHealthcheckFailures(t *testing.T) {
	unhealthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer unhealthy.Close()

	cases := []struct {
		url  string
		code int
	}{
		{unhealthy.URL, 1},
		{"http://" + freeAddr(t) + "/healthz", 1},
		{"://bad", 2},
	}
	for _, c := range cases {
		if code, _, _ := runCmd(t, context.Background(), "healthcheck", "-url", c.url, "-timeout", "1s"); code != c.code {
			t.Errorf("%s: exit %d, want %d", c.url, code, c.code)
		}
	}
}

func TestServeRefusesADataDirectoryInUse(t *testing.T) {
	dir := t.TempDir()
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", dir)
	if code != 1 || !strings.Contains(errOut, "in use by another process") {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Store.CreateSpace("admin", "PLAT", "Platform"); err != nil {
		t.Fatal(err)
	}
	db.Close()

	code, out, _ := runCmd(t, context.Background(), "check", "-data-dir", dir)
	if code != 0 || !strings.Contains(out, "ok: 1 events in 1 batches") || strings.Contains(out, "erased") {
		t.Errorf("exit %d, output %q", code, out)
	}

	path := filepath.Join(dir, wal.FileName)
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, data[:len(data)-3], 0o640); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runCmd(t, context.Background(), "check", "-data-dir", dir); code != 0 || !strings.Contains(out, "interrupted write") {
		t.Errorf("torn tail: exit %d, output %q", code, out)
	}

	if err := os.WriteFile(path, []byte("not a log file"), 0o640); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCmd(t, context.Background(), "check", "-data-dir", dir); code != 1 || !strings.Contains(errOut, "corrupt") {
		t.Errorf("corrupt log: exit %d, stderr %q", code, errOut)
	}
}

func TestCheckReportsErasedContent(t *testing.T) {
	dir := t.TempDir()
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := db.Store
	steps := []error{
		s.DefineType("admin", item.TypeDef{Name: "page"}),
		s.CreateSpace("admin", "PLAT", "Platform"),
	}
	it, err := s.Create("anna", item.NewItem{Space: "PLAT", Type: "page", Title: "secret"})
	steps = append(steps, err, s.Trash("anna", it.ID), s.Purge("anna", it.ID), db.Close())
	for _, err := range steps {
		if err != nil {
			t.Fatal(err)
		}
	}
	if code, out, _ := runCmd(t, context.Background(), "check", "-data-dir", dir); code != 0 || !strings.Contains(out, "1 events have erased content") {
		t.Errorf("exit %d, output %q", code, out)
	}
}

func TestServeUsesTheGivenAdministrator(t *testing.T) {
	t.Setenv("OT_ADMIN_USERNAME", "root")
	t.Setenv("OT_ADMIN_PASSWORD", "short")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "cannot set up the administrator") {
		t.Errorf("a too short password: exit %d, stderr %q", code, errOut)
	}

	dir := t.TempDir()
	t.Setenv("OT_ADMIN_PASSWORD", "root's own password")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // stop right after start-up
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", dir)
	if code != 0 || !strings.Contains(errOut, "created the first administrator\" username=root") {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, _, err := db.Accounts.Login("root", "root's own password", "x"); err != nil {
		t.Errorf("the given password does not log in: %v", err)
	}
}

// When admin is held only by IDs no account has, the start warns and
// repairs nothing by itself; it gives the role to the account
// OT_ADMIN_USERNAME names, and only when it is set
// (ADR-0258).
func TestServeWarnsWhenNoAdministratorHasAnAccount(t *testing.T) {
	dir := t.TempDir()
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := db.EnsureAdmin("admin", "the admin's password")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Write(func(s *item.Store) error {
		if err := s.GrantSystemRole(storage.SystemActor, "0123456789abcdef", item.RoleAdmin); err != nil {
			return err
		}
		return s.RevokeSystemRole(storage.SystemActor, string(b.User.ID), item.RoleAdmin)
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	isAdmin := func() bool {
		db, _, err := storage.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		held := false
		db.Read(func(s *item.Store) { held = s.HasSystemRole(string(b.User.ID), item.RoleAdmin) })
		return held
	}
	serve := func() (int, string) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		code, _, errOut := runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", dir)
		return code, errOut
	}

	// Not named: a warning, the account named admin stays as it is.
	t.Setenv("OT_ADMIN_USERNAME", "")
	if code, errOut := serve(); code != 0 || !strings.Contains(errOut, "no holder of the administrator role has an account") || !strings.Contains(errOut, "0123456789abcdef") || isAdmin() {
		t.Fatalf("not named: exit %d, stderr %q", code, errOut)
	}
	// Named, but no such account: a warning, and the server runs.
	t.Setenv("OT_ADMIN_USERNAME", "nobody")
	if code, errOut := serve(); code != 0 || !strings.Contains(errOut, "there is no account") || !strings.Contains(errOut, "nobody") || isAdmin() {
		t.Fatalf("named, no account: exit %d, stderr %q", code, errOut)
	}
	// Named: the account becomes an administrator.
	t.Setenv("OT_ADMIN_USERNAME", "admin")
	if code, errOut := serve(); code != 0 || !strings.Contains(errOut, "gave the administrator role to the account the operator named") || !isAdmin() {
		t.Fatalf("named: exit %d, stderr %q", code, errOut)
	}
}

func TestSingleSignOnConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_OIDC_ISSUER", "https://idp.example")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "single sign-on is misconfigured") {
		t.Errorf("incomplete configuration: exit %d, stderr %q", code, errOut)
	}
	t.Setenv("OT_OIDC_CLIENT_ID", "wiki")
	t.Setenv("OT_OIDC_REDIRECT_URL", "https://wiki.example/api/oidc/callback")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "single sign-on enabled") {
		t.Errorf("complete configuration: exit %d, stderr %q", code, errOut)
	}
}

func TestTrustedProxiesConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_TRUSTED_PROXIES", "0.0.0.0/0")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_TRUSTED_PROXIES is unusable") {
		t.Errorf("trusting everyone: exit %d, stderr %q", code, errOut)
	}
	t.Setenv("OT_TRUSTED_PROXIES", "172.17.0.1, 10.0.0.0/8")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "trusting forwarded headers") || !strings.Contains(errOut, "172.17.0.1/32,10.0.0.0/8") {
		t.Errorf("valid list: exit %d, stderr %q", code, errOut)
	}
}

func TestRunAsConfiguration(t *testing.T) {
	t.Setenv("OT_RUN_AS", "0:0")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_RUN_AS is unusable") {
		t.Errorf("root as target: exit %d, stderr %q", code, errOut)
	}
}

func TestLinkCheckConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_LINKCHECK", "yes")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_LINKCHECK is unusable") {
		t.Errorf("unknown value: exit %d, stderr %q", code, errOut)
	}
	t.Setenv("OT_LINKCHECK", "on")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "link checking is on") {
		t.Errorf("on: exit %d, stderr %q", code, errOut)
	}
}

// TestLinkPreviewsConfiguration: the server reads web pages only when
// OT_LINK_PREVIEWS is on, the own network only when allowed besides
// (ADR-0208); an unusable value stops it.
func TestLinkPreviewsConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	for _, c := range []struct{ previews, private, want string }{
		{"yes", "", "OT_LINK_PREVIEWS is unusable"},
		{"on", "maybe", "OT_LINK_PREVIEWS_ALLOW_PRIVATE is unusable"},
	} {
		t.Setenv("OT_LINK_PREVIEWS", c.previews)
		t.Setenv("OT_LINK_PREVIEWS_ALLOW_PRIVATE", c.private)
		code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
		if code != 1 || !strings.Contains(errOut, c.want) {
			t.Errorf("%+v: exit %d, stderr %q", c, code, errOut)
		}
	}
	t.Setenv("OT_LINK_PREVIEWS", "on")
	t.Setenv("OT_LINK_PREVIEWS_ALLOW_PRIVATE", "on")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut := runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "link previews are on") || !strings.Contains(errOut, "own network") {
		t.Errorf("on: exit %d, stderr %q", code, errOut)
	}
}

func TestCalendarFeedsConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_CALENDAR_FEEDS", "maybe")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_CALENDAR_FEEDS is unusable") {
		t.Errorf("unknown value: exit %d, stderr %q", code, errOut)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, v := range []string{"", "off"} {
		t.Setenv("OT_CALENDAR_FEEDS", v)
		code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
		if code != 0 || strings.Contains(errOut, "calendar feeds are on") {
			t.Errorf("%q: exit %d, stderr %q", v, code, errOut)
		}
	}
	t.Setenv("OT_CALENDAR_FEEDS", "on")
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "calendar feeds are on") {
		t.Errorf("on: exit %d, stderr %q", code, errOut)
	}
}

func TestAlbumLinksConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	t.Setenv("OT_ALBUM_LINKS", "maybe")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 1 || !strings.Contains(errOut, "OT_ALBUM_LINKS is unusable") {
		t.Errorf("unknown value: exit %d, stderr %q", code, errOut)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, v := range []string{"", "off"} {
		t.Setenv("OT_ALBUM_LINKS", v)
		code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
		if code != 0 || strings.Contains(errOut, "album links are on") {
			t.Errorf("%q: exit %d, stderr %q", v, code, errOut)
		}
	}
	t.Setenv("OT_ALBUM_LINKS", "on")
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "album links are on") {
		t.Errorf("on: exit %d, stderr %q", code, errOut)
	}
}

func TestAuditExpiryRunsOnEveryTick(t *testing.T) {
	db, _, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.Audit.Record(audit.Entry{Event: audit.Login})
	var logs bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	tick := make(chan time.Time)
	done := make(chan struct{})
	go func() { expireAudit(ctx, db, slog.New(slog.NewTextHandler(&logs, nil)), tick); close(done) }()
	tick <- time.Now() // nothing to expire
	tick <- time.Now().AddDate(11, 0, 0)
	cancel()
	<-done
	if !strings.Contains(logs.String(), "expired audit entries") || strings.Count(logs.String(), "removed=") != 1 {
		t.Fatalf("logs: %s", logs.String())
	}
}

// TestShutdownEndsLiveSessions: an open event stream must not hold up the
// graceful shutdown, and a draft in it is committed, not lost.
func TestShutdownEndsLiveSessions(t *testing.T) {
	t.Setenv("OT_ADMIN_USERNAME", "root")
	t.Setenv("OT_ADMIN_PASSWORD", "root's own password")
	addr, dir := freeAddr(t), t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	var errOut bytes.Buffer
	go func() { done <- run(ctx, []string{"serve", "-addr", addr, "-data-dir", dir}, io.Discard, &errOut) }()
	base := "http://" + addr
	deadline := time.Now().Add(60 * time.Second)
	for {
		if res, err := http.Get(base + "/healthz"); err == nil {
			res.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	call := func(method, path, body string, want int) []byte {
		t.Helper()
		req, _ := http.NewRequest(method, base+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		if res.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, data)
		}
		return data
	}
	call("POST", "/api/login", `{"username":"root","password":"root's own password"}`, http.StatusOK)
	call("POST", "/api/types", `{"name":"page","body":true}`, http.StatusCreated)
	call("POST", "/api/spaces", `{"key":"PLAT","name":"Platform"}`, http.StatusCreated)
	call("POST", "/api/items", `{"space":"PLAT","type":"page","title":"p"}`, http.StatusCreated)
	call("PUT", "/api/items/PLAT-1/body", `{"blocks":[{"kind":"paragraph","text":"before"}]}`, http.StatusOK)

	res, err := c.Get(base + "/api/items/PLAT-1/live")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	r := bufio.NewReader(res.Body)
	var snap struct {
		Client string `json:"client"`
		Blocks []struct {
			ID string `json:"id"`
		} `json:"blocks"`
	}
	for snap.Client == "" {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(line, "data: ") {
			_ = json.Unmarshal([]byte(line[6:]), &snap)
		}
	}
	call("POST", "/api/items/PLAT-1/live", `{"client":"`+snap.Client+`","ops":[{"op":"set","id":"`+snap.Blocks[0].ID+`","block":{"kind":"paragraph","text":"after"}}]}`, http.StatusNoContent)

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("serve exited %d:\n%s", code, errOut.String())
		}
	case <-time.After(8 * time.Second):
		t.Fatal("an open stream held up the shutdown")
	}
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	it, err := db.Store.ByKey("PLAT-1")
	if err != nil || it.Body.Blocks[0].Text != "after" {
		t.Fatalf("draft not committed: %v %v", it.Body, err)
	}
}

func TestRestore(t *testing.T) {
	backup.Iterations = 1000
	src := t.TempDir()
	db, _, err := storage.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Store.CreateSpace("admin", "PLAT", "Platform"); err != nil {
		t.Fatal(err)
	}
	files, err := db.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "b.orbithek")
	out, _ := os.Create(file)
	if err := backup.Write(out, "a long passphrase", files, "test", time.Now()); err != nil {
		t.Fatal(err)
	}
	out.Close()
	db.Close()

	target := filepath.Join(t.TempDir(), "restored")
	if code, _, errOut := runCmd(t, context.Background(), "restore", "-from", file, "-data-dir", target); code != 2 || !strings.Contains(errOut, "OT_BACKUP_PASSPHRASE") {
		t.Errorf("no passphrase: exit %d, %q", code, errOut)
	}
	t.Setenv("OT_BACKUP_PASSPHRASE", "the wrong one!")
	if code, _, errOut := runCmd(t, context.Background(), "restore", "-from", file, "-data-dir", target); code != 1 || !strings.Contains(errOut, "passphrase") {
		t.Errorf("wrong passphrase: exit %d, %q", code, errOut)
	}
	passFile := filepath.Join(t.TempDir(), "pass")
	os.WriteFile(passFile, []byte("a long passphrase\r\nsecond line\n"), 0o600)
	code, out2, errOut := runCmd(t, context.Background(), "restore", "-from", file, "-data-dir", target, "-passphrase-file", passFile)
	if code != 0 || !strings.Contains(out2, "restored a backup") {
		t.Fatalf("exit %d, %q %q", code, out2, errOut)
	}
	if code, out, _ := runCmd(t, context.Background(), "check", "-data-dir", target); code != 0 || !strings.Contains(out, "ok: 1 events") {
		t.Fatalf("restored directory: exit %d, %q", code, out)
	}
	if code, _, _ := runCmd(t, context.Background(), "restore", "-data-dir", target); code != 2 {
		t.Errorf("without -from: exit %d", code)
	}
}

// A budget from the environment is put in force, a bad one is logged and
// ignored, and neither stops the server (ADR-0015).
func TestApplyBudgets(t *testing.T) {
	t.Cleanup(func() { budget.Set(budget.Default()) })
	var logs bytes.Buffer
	applyBudgets(func(k string) string {
		return map[string]string{
			"OT_BUDGET_PAGE_ITEMS":    "42",
			"OT_BUDGET_LIVE_SESSIONS": "lots",
		}[k]
	}, slog.New(slog.NewTextHandler(&logs, nil)))
	if got := budget.Get(); got.PageItems != 42 || got.LiveSessions != budget.Default().LiveSessions {
		t.Fatalf("budgets in force: %+v", got)
	}
	for _, want := range []string{"OT_BUDGET_LIVE_SESSIONS", "keeping the default", "OT_BUDGET_PAGE_ITEMS=42"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, logs.String())
		}
	}
}

// The mcp command relays tool calls to the server with the token from the
// environment, and refuses to start without one.
func TestMCPStdio(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Write([]byte(`{"spaces":[{"key":"PLAT"}]}`))
	}))
	defer srv.Close()
	old := stdin
	t.Cleanup(func() { stdin = old })

	t.Setenv("OT_TOKEN", "")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"mcp", "-url", srv.URL}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "OT_TOKEN") {
		t.Fatalf("without a token: exit %d, %s", code, errOut.String())
	}

	t.Setenv("OT_TOKEN", "ot_test")
	stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_spaces","arguments":{}}}` + "\n")
	out.Reset()
	if code := run(context.Background(), []string{"mcp", "-url", srv.URL}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if auth != "Bearer ot_test" || !strings.Contains(out.String(), `PLAT`) || !strings.Contains(out.String(), `"isError":false`) {
		t.Fatalf("auth %q, output %s", auth, out.String())
	}
	stdin = strings.NewReader(strings.Repeat("x", int(budget.Get().BodyRequestBytes)+1))
	if code := run(context.Background(), []string{"mcp", "-url", srv.URL}, &out, &errOut); code != 1 {
		t.Fatalf("an oversized line: exit %d", code)
	}
	if code := run(context.Background(), []string{"mcp", "-nope"}, &out, &errOut); code != 2 {
		t.Fatalf("a bad flag: exit %d", code)
	}
}

// tlsServer answers every request with body over TLS, with a certificate
// for 127.0.0.1 from the files given.
func tlsServer(t *testing.T, certFile, keyFile, body string) *httptest.Server {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(body))
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv
}

// TestCommandsTrustAnOrganisationsAuthority: mcp and healthcheck reach a
// server whose certificate an organisation's own authority signed once
// they are given that authority's file, by flag or OT_TLS_CA, and refuse
// it without (ADR-0244).
func TestCommandsTrustAnOrganisationsAuthority(t *testing.T) {
	dir := t.TempDir()
	ca := certstest.NewCA(t, dir, "ca")
	certFile, keyFile := ca.Write(t, dir, "wiki", "127.0.0.1")
	srv := tlsServer(t, certFile, keyFile, `{"spaces":[{"key":"PLAT"}]}`)
	other := certstest.NewCA(t, dir, "other")
	missing := filepath.Join(dir, "none.pem")
	old := stdin
	t.Cleanup(func() { stdin = old })
	t.Setenv("OT_TOKEN", "ot_test")
	t.Setenv("OT_TLS_CA", "")
	t.Setenv("OT_TLS_CERT", "")

	call := func(args ...string) (int, string, string) {
		stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_spaces","arguments":{}}}` + "\n")
		return runCmd(t, context.Background(), append([]string{"mcp", "-url", srv.URL}, args...)...)
	}
	if code, out, _ := call(); code != 0 || strings.Contains(out, "PLAT") || !strings.Contains(out, `"isError":true`) {
		t.Errorf("mcp without the authority: exit %d, output %s", code, out)
	}
	if code, out, errOut := call("-tls-ca", ca.File); code != 0 || !strings.Contains(out, "PLAT") || !strings.Contains(out, `"isError":false`) {
		t.Errorf("mcp with the authority: exit %d, output %s, stderr %s", code, out, errOut)
	}
	if code, out, _ := call("-tls-ca", other.File); code != 0 || strings.Contains(out, "PLAT") {
		t.Errorf("mcp with another authority: exit %d, output %s", code, out)
	}
	if code, _, errOut := call("-tls-ca", missing); code != 2 || !strings.Contains(errOut, "none.pem") {
		t.Errorf("mcp with a missing file: exit %d, stderr %q", code, errOut)
	}

	probe := func(args ...string) int {
		code, _, _ := runCmd(t, context.Background(), append([]string{"healthcheck", "-url", srv.URL, "-timeout", "5s"}, args...)...)
		return code
	}
	if code := probe(); code != 1 {
		t.Errorf("healthcheck without the authority: exit %d, want 1", code)
	}
	if code := probe("-tls-ca", ca.File); code != 0 {
		t.Errorf("healthcheck with the authority: exit %d, want 0", code)
	}
	if code := probe("-tls-ca", other.File); code != 1 {
		t.Errorf("healthcheck with another authority: exit %d, want 1", code)
	}
	if code := probe("-tls-ca", missing); code != 2 {
		t.Errorf("healthcheck with a missing file: exit %d, want 2", code)
	}
	// The server's own certificate files say more than an authority does:
	// given both, the probe trusts exactly those certificates.
	if code := probe("-tls-cert", certFile, "-tls-ca", other.File); code != 0 {
		t.Errorf("healthcheck with the certificate files and another authority: exit %d, want 0", code)
	}

	t.Setenv("OT_TLS_CA", ca.File)
	if code, out, _ := call(); code != 0 || !strings.Contains(out, "PLAT") {
		t.Errorf("mcp with the authority from the environment: exit %d, output %s", code, out)
	}
	if code := probe(); code != 0 {
		t.Errorf("healthcheck with the authority from the environment: exit %d, want 0", code)
	}
}

// TestEngineAuthoritiesConfiguration: OT_ENGINE_TLS_CA names the
// authorities the server trusts for its calls to process engines; a file
// that cannot be used stops the server at its start
// (ADR-0245).
func TestEngineAuthoritiesConfiguration(t *testing.T) {
	t.Setenv("OT_ADMIN_PASSWORD", "a given password!")
	dir := t.TempDir()
	ca := certstest.NewCA(t, dir, "ca")

	t.Setenv("OT_ENGINE_TLS_CA", filepath.Join(dir, "none.pem"))
	dataDir := filepath.Join(t.TempDir(), "data")
	code, _, errOut := runCmd(t, context.Background(), "serve", "-addr", freeAddr(t), "-data-dir", dataDir)
	if code != 1 || !strings.Contains(errOut, "OT_ENGINE_TLS_CA is unusable") {
		t.Errorf("a missing file: exit %d, stderr %q", code, errOut)
	}

	t.Setenv("OT_ENGINE_TLS_CA", ca.File)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || !strings.Contains(errOut, "process engines are verified against") {
		t.Errorf("the authority's file: exit %d, stderr %q", code, errOut)
	}

	t.Setenv("OT_ENGINE_TLS_CA", "")
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	code, _, errOut = runCmd(t, ctx, "serve", "-addr", freeAddr(t), "-data-dir", t.TempDir())
	if code != 0 || strings.Contains(errOut, "process engines are verified against") {
		t.Errorf("without the setting: exit %d, stderr %q", code, errOut)
	}
}

func TestNotifierFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	n, every, err := notifierFromEnv(env(nil))
	if err != nil || n.Mail() || every != 15*time.Minute {
		t.Fatalf("defaults: %v %v %v", n.Mail(), every, err)
	}
	n, every, err = notifierFromEnv(env(map[string]string{"OT_SMTP_HOST": "mail.example.org", "OT_SMTP_FROM": "wiki@example.org",
		"OT_SMTP_SECURITY": "tls", "OT_PUBLIC_URL": "https://wiki.example.org", "OT_DIGEST_MINUTES": "0"}))
	if err != nil || !n.Mail() || every != 0 || n.Status().MailHost != "mail.example.org" {
		t.Fatalf("mail: %+v %v %v", n.Status(), every, err)
	}
	for name, m := range map[string]map[string]string{
		"no sender":    {"OT_SMTP_HOST": "mail.example.org"},
		"bad port":     {"OT_SMTP_HOST": "h", "OT_SMTP_FROM": "a@b.org", "OT_SMTP_PORT": "x"},
		"bad minutes":  {"OT_DIGEST_MINUTES": "-1"},
		"bad private":  {"OT_WEBHOOKS_PRIVATE": "yes"},
		"bad url":      {"OT_PUBLIC_URL": "wiki.example.org"},
		"bad security": {"OT_SMTP_HOST": "h", "OT_SMTP_FROM": "a@b.org", "OT_SMTP_SECURITY": "ssl"},
	} {
		if _, _, err := notifierFromEnv(env(m)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSingleSignOnProvidersFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	none, err := ssoFromEnv(env(nil))
	if err != nil || len(none) != 0 {
		t.Fatalf("none: %v %v", none, err)
	}
	tenant := "72f988bf-86f1-41af-91ab-2d7cd011db47"
	got, err := ssoFromEnv(env(map[string]string{
		"OT_PUBLIC_URL":      "https://wiki.example.org/",
		"OT_ENTRA_TENANT_ID": tenant, "OT_ENTRA_CLIENT_ID": "e", "OT_ENTRA_CLIENT_SECRET": "es",
		"OT_GOOGLE_CLIENT_ID": "g", "OT_GOOGLE_CLIENT_SECRET": "gs", "OT_GOOGLE_DOMAINS": "example.org, example.ch",
	}))
	if err != nil || len(got) != 2 {
		t.Fatalf("entra and google: %v %v", got, err)
	}
	if got[0].ID() != "entra" || got[0].Issuer() != "https://login.microsoftonline.com/"+tenant+"/v2.0" || got[0].Kind() != "microsoft" {
		t.Errorf("entra %s %s", got[0].ID(), got[0].Issuer())
	}
	if got[1].ID() != "google" || got[1].Issuer() != "https://accounts.google.com" || len(got[1].Domains()) != 2 {
		t.Errorf("google %s %v", got[1].Issuer(), got[1].Domains())
	}
	for name, m := range map[string]map[string]string{
		"tenant by name": {"OT_PUBLIC_URL": "https://w.example", "OT_ENTRA_TENANT_ID": "contoso.onmicrosoft.com", "OT_ENTRA_CLIENT_ID": "e", "OT_ENTRA_CLIENT_SECRET": "s"},
		"no tenant":      {"OT_PUBLIC_URL": "https://w.example", "OT_ENTRA_CLIENT_ID": "e", "OT_ENTRA_CLIENT_SECRET": "s"},
		"no secret":      {"OT_PUBLIC_URL": "https://w.example", "OT_GOOGLE_CLIENT_ID": "g"},
		"no callback":    {"OT_GOOGLE_CLIENT_ID": "g", "OT_GOOGLE_CLIENT_SECRET": "s"},
		"generic, no ID": {"OT_PUBLIC_URL": "https://w.example", "OT_OIDC_ISSUER": "https://idp.example"},
	} {
		if _, err := ssoFromEnv(env(m)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// restore finds the chain of automatic backups in a directory, or the one
// an incremental backup belongs to (ADR-0073).
func TestRestoreAChain(t *testing.T) {
	backup.Iterations = 1000
	t.Setenv("OT_BACKUP_PASSPHRASE", "a long passphrase")
	db, _, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dir := t.TempDir()
	at := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	var base *backup.Manifest
	var names []string
	for i, key := range []string{"ONE", "TWO", "THREE"} {
		if err := db.Store.CreateSpace("admin", key, key); err != nil {
			t.Fatal(err)
		}
		files, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		id, _ := backup.NewID()
		chain := id
		if base != nil {
			chain = base.Chain
		}
		name := backup.FileName(at.Add(time.Duration(i)*time.Hour), chain, i)
		out, _ := os.Create(filepath.Join(dir, name))
		m, err := backup.WriteBackup(out, files, backup.Options{Passphrase: "a long passphrase", Build: "test", Now: at, ID: id, Base: base})
		out.Close()
		if err != nil {
			t.Fatal(err)
		}
		base, names = &m, append(names, name)
	}
	spaces := func(target string) int {
		t.Helper()
		r, _, err := storage.Open(target)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		return len(r.Store.Spaces())
	}
	for name, c := range map[string]struct {
		args []string
		want int
	}{
		"the directory":         {[]string{"-from", dir}, 3},
		"the directory, at":     {[]string{"-from", dir, "-at", names[1]}, 2},
		"an incremental backup": {[]string{"-from", filepath.Join(dir, names[1])}, 2},
		"the full backup":       {[]string{"-from", filepath.Join(dir, names[0])}, 1},
		"files in order":        {[]string{"-from", filepath.Join(dir, names[0]), "-from", filepath.Join(dir, names[1]), "-from", filepath.Join(dir, names[2])}, 3},
	} {
		target := filepath.Join(t.TempDir(), "r")
		code, out, errOut := runCmd(t, context.Background(), append([]string{"restore", "-data-dir", target}, c.args...)...)
		if code != 0 {
			t.Fatalf("%s: exit %d %q", name, code, errOut)
		}
		if got := spaces(target); got != c.want {
			t.Errorf("%s: %d spaces, want %d (%s)", name, got, c.want, out)
		}
	}
	empty := t.TempDir()
	for name, args := range map[string][]string{
		"-at with files":     {"-from", filepath.Join(dir, names[0]), "-from", filepath.Join(dir, names[1]), "-at", names[1]},
		"-at with a file":    {"-from", filepath.Join(dir, names[0]), "-at", names[1]},
		"-at unknown":        {"-from", dir, "-at", "nothing.orbithek"},
		"an empty directory": {"-from", empty},
		"a missing file":     {"-from", filepath.Join(dir, "missing.orbithek")},
	} {
		if code, _, _ := runCmd(t, context.Background(), append([]string{"restore", "-data-dir", filepath.Join(t.TempDir(), "r")}, args...)...); code != 1 {
			t.Errorf("%s: exit %d", name, code)
		}
	}
	// A remote destination needs its credentials from the environment.
	if code, _, errOut := runCmd(t, context.Background(), "restore", "-data-dir", filepath.Join(t.TempDir(), "r"), "-from", "s3://bucket/wiki?endpoint=https://127.0.0.1:1"); code != 1 || !strings.Contains(errOut, "OT_BACKUP_ACCESS_KEY") {
		t.Errorf("a remote destination without keys: exit %d %q", code, errOut)
	}
	t.Setenv("OT_BACKUP_ACCESS_KEY", "a")
	t.Setenv("OT_BACKUP_SECRET_KEY", "b")
	if code, _, errOut := runCmd(t, context.Background(), "restore", "-data-dir", filepath.Join(t.TempDir(), "r"), "-from", "s3://bucket/wiki?endpoint=https://127.0.0.1:1"); code != 1 || !strings.Contains(errOut, "s3:") {
		t.Errorf("an unreachable remote destination: exit %d %q", code, errOut)
	}
	if paths, err := pickChain(names, names[1], "remote"); err != nil || len(paths) != 2 || paths[1] != names[1] {
		t.Errorf("picked %v %v", paths, err)
	}
	os.Remove(filepath.Join(dir, names[0]))
	if code, _, errOut := runCmd(t, context.Background(), "restore", "-data-dir", filepath.Join(t.TempDir(), "r"), "-from", dir); code != 1 || !strings.Contains(errOut, "missing") {
		t.Errorf("a chain without its full backup: exit %d %q", code, errOut)
	}
}

// TestNextAt: the automatic clean-up of the album runs at a fixed hour of
// the server's local time, today if it is still to come, else tomorrow,
// across a change to summer time (ADR-0105).
func TestNextAt(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ now, want time.Time }{
		{time.Date(2026, 10, 23, 1, 30, 0, 0, zurich), time.Date(2026, 10, 23, 3, 0, 0, 0, zurich)},
		{time.Date(2026, 10, 23, 3, 0, 0, 0, zurich), time.Date(2026, 10, 24, 3, 0, 0, 0, zurich)},
		{time.Date(2026, 10, 23, 14, 0, 0, 0, zurich), time.Date(2026, 10, 24, 3, 0, 0, 0, zurich)},
		{time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)},
		{time.Date(2027, 3, 27, 12, 0, 0, 0, zurich), time.Date(2027, 3, 28, 3, 0, 0, 0, zurich)},
	}
	for _, c := range cases {
		if got := nextAt(c.now, albumCleanHour); !got.Equal(c.want) {
			t.Errorf("after %v: %v, want %v", c.now, got, c.want)
		}
	}
}

// TestDailyAtSendsAtTheHour: with a clock just before the hour, the tick
// comes at once; it stops with its context.
func TestDailyAtSendsAtTheHour(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	at := time.Date(2026, 10, 23, 2, 59, 59, 999_000_000, time.UTC)
	start := time.Now()
	ticks := dailyAt(ctx, albumCleanHour, func() time.Time { return at.Add(time.Since(start)) })
	select {
	case <-ticks:
	case <-time.After(5 * time.Second):
		t.Fatal("no tick at the hour")
	}
	cancel()
}

// TestRunWhiteboards ticks the live whiteboards until it is stopped, and
// shuts them down then (ADR-0169).
func TestRunWhiteboards(t *testing.T) {
	hub := whiteboard.NewHub(nil)
	ctx, stop := context.WithCancel(context.Background())
	tick := make(chan time.Time)
	done := make(chan struct{})
	go func() { runWhiteboards(ctx, hub, tick); close(done) }()
	tick <- time.Now()
	tick <- time.Now()
	stop()
	<-done
	if n, _ := hub.Stats(); n != 0 {
		t.Fatal("sessions left")
	}
}
