// Command orbithek is the product's single binary (ADR-0024): the
// server, the API and the embedded web UI in one executable, for every
// supported platform and as a container image.
//
//	orbithek serve [-addr :8080] [-data-dir data] [-tls-cert FILE -tls-key FILE]... [-redirect-addr :80]
//	orbithek check [-data-dir data]
//	orbithek import -from SOURCE -site URL [-spaces KEY,...] [-projects KEY,...] [-data-dir data]
//	orbithek healthcheck [-url http://127.0.0.1:8080/healthz] [-tls-cert FILE]... [-tls-ca FILE]
//	orbithek mcp [-url http://127.0.0.1:8080] [-tls-ca FILE]
//	orbithek version
package main

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dbuchs7/orbithek/internal/autobackup"
	"github.com/dbuchs7/orbithek/internal/backup"
	"github.com/dbuchs7/orbithek/internal/backup/dest"
	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/buildinfo"
	"github.com/dbuchs7/orbithek/internal/certs"
	"github.com/dbuchs7/orbithek/internal/collab"
	"github.com/dbuchs7/orbithek/internal/connector"
	"github.com/dbuchs7/orbithek/internal/engine"
	"github.com/dbuchs7/orbithek/internal/engineauth"
	"github.com/dbuchs7/orbithek/internal/extcal"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/linkcheck"
	"github.com/dbuchs7/orbithek/internal/linkpreview"
	"github.com/dbuchs7/orbithek/internal/mcp"
	"github.com/dbuchs7/orbithek/internal/notify"
	"github.com/dbuchs7/orbithek/internal/photosource"
	"github.com/dbuchs7/orbithek/internal/privdrop"
	"github.com/dbuchs7/orbithek/internal/server"
	"github.com/dbuchs7/orbithek/internal/sso"
	"github.com/dbuchs7/orbithek/internal/storage"
	"github.com/dbuchs7/orbithek/internal/tasklink"
	"github.com/dbuchs7/orbithek/internal/web"
	"github.com/dbuchs7/orbithek/internal/whiteboard"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

const usage = `Usage: orbithek <command> [flags]

Commands:
  serve        run the server
  check        verify a data directory without changing it
  restore      restore a backup into a new data directory
  import       import spaces from another product (ADR-0023)
  healthcheck  exit 0 if a running server answers its liveness probe
  mcp          serve the MCP tools of a running server on stdin and stdout
  master-key   print a new master key for the keys file (OT_MASTER_KEY)
  version      print the version

Run "orbithek <command> -h" for the flags of a command.
`

// stdin is what the mcp command reads; a variable so its test can feed it.
var stdin io.Reader = os.Stdin

// run executes one command and returns the process exit code: 0 on success,
// 1 on failure, 2 on wrong usage.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "serve":
		return serve(ctx, args, stderr)
	case "check":
		return check(args, stdout, stderr)
	case "restore":
		return restore(args, stdout, stderr)
	case "import":
		return importCmd(ctx, args, stdout, stderr)
	case "healthcheck":
		return healthcheck(ctx, args, stderr)
	case "mcp":
		return mcpStdio(ctx, args, stdin, stdout, stderr)
	case "master-key":
		// A new master key for the keys file, to be kept apart from the
		// data directory (ADR-0272).
		k, err := storage.NewMasterKey()
		if err != nil {
			fmt.Fprintln(stderr, "master-key:", err)
			return 1
		}
		fmt.Fprintln(stdout, k)
		return 0
	case "version":
		fmt.Fprintln(stdout, buildinfo.Get())
		return 0
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", cmd, usage)
		return 2
	}
}

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

// parseFailed maps a flag parse error to an exit code; -h is not a failure.
func parseFailed(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

func serve(ctx context.Context, args []string, stderr io.Writer) int {
	fs := newFlags("serve", stderr)
	addr := fs.String("addr", ":8080", "address to listen on")
	dataDir := fs.String("data-dir", defaultDataDir, "directory holding the event log")
	var certFiles, keyFiles fileList
	fs.Var(&certFiles, "tls-cert", "PEM certificate chain to answer HTTPS with on -addr instead of a reverse proxy doing it; given once per certificate, the name a client asks for chooses among them and the first answers every other (default: $OT_TLS_CERT, separated by commas)")
	fs.Var(&keyFiles, "tls-key", "PEM private key of the -tls-cert given at the same place (default: $OT_TLS_KEY)")
	redirectAddr := fs.String("redirect-addr", os.Getenv("OT_REDIRECT_ADDR"), "with -tls-cert: address to answer plain HTTP on, e.g. :80, by sending readers to HTTPS (default: $OT_REDIRECT_ADDR)")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	pairs, err := certs.Pairs(tlsFiles(certFiles, keyFiles, os.Getenv))
	if err != nil {
		fmt.Fprintln(stderr, "serve:", err)
		return 2
	}
	if *redirectAddr != "" && len(pairs) == 0 {
		fmt.Fprintln(stderr, "serve: -redirect-addr needs -tls-cert and -tls-key: without them nothing answers the HTTPS it sends readers to")
		return 2
	}
	log := slog.New(slog.NewTextHandler(stderr, nil))
	log.Info("starting", "build", buildinfo.Get().String())
	applyBudgets(os.Getenv, log)

	// Started as root with OT_RUN_AS set (the container image does,
	// ADR-0038), the server hands the data directory to that account and
	// gives root up before it opens anything.
	if v := os.Getenv("OT_RUN_AS"); v != "" {
		to, err := privdrop.Parse(v)
		if err != nil {
			log.Error("OT_RUN_AS is unusable", "err", err)
			return 1
		}
		dropped, err := privdrop.Drop(*dataDir, to)
		if err != nil {
			log.Error("cannot give up root", "err", err)
			return 1
		}
		if dropped {
			log.Info("gave up root", "uid", to.UID, "gid", to.GID, "data-dir", *dataDir)
		}
	}

	// The certificates are read after root is given up, as every renewal
	// is, and before the data directory is touched (ADR-0242).
	var tlsConfig *tls.Config
	if len(pairs) > 0 {
		store, err := certs.Open(pairs, log)
		if err != nil {
			log.Error("cannot serve TLS", "err", err)
			return 1
		}
		tlsConfig = store.Config()
	}

	db, rec, err := storage.OpenWith(*dataDir, storage.Options{Log: log})
	if err != nil {
		log.Error("cannot open the data directory", "dir", *dataDir, "err", err)
		return 1
	}
	defer db.Close()
	if rec.Torn > 0 {
		log.Warn("dropped an interrupted write", "bytes", rec.Torn)
	}
	if rec.Shredded > 0 {
		log.Info("destroyed leftover item keys", "keys", rec.Shredded)
	}
	switch {
	case rec.MasterKey != "" && rec.Rewrapped > 0:
		log.Info("the keys file is protected by the master key now", "master", rec.MasterKey, "keys", rec.Rewrapped)
	case rec.MasterKey != "":
		log.Info("the keys file is protected by a master key", "master", rec.MasterKey)
	case rec.Rewrapped > 0:
		log.Warn("the master key was taken off the keys file: item keys are stored as they are", "keys", rec.Rewrapped)
	}
	log.Info("data directory open", "dir", *dataDir, "events", rec.Events)

	if err := ensureAdmin(db, log); err != nil {
		log.Error("cannot set up the administrator", "err", err)
		return 1
	}

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	go expireAudit(ctx, db, log, ticker.C)
	go cleanAlbum(ctx, db, log, dailyAt(ctx, albumCleanHour, time.Now))
	go emptyTrash(ctx, db, log, dailyAt(ctx, trashEmptyHour, time.Now))
	go expireConversations(ctx, db, log, dailyAt(ctx, conversationExpireHour, time.Now))

	proxies, err := server.ParseTrustedProxies(os.Getenv("OT_TRUSTED_PROXIES"))
	if err != nil {
		log.Error("OT_TRUSTED_PROXIES is unusable", "err", err)
		return 1
	}
	if len(proxies) > 0 {
		names := make([]string, len(proxies))
		for i, p := range proxies {
			names[i] = p.String()
		}
		log.Info("trusting forwarded headers", "proxies", strings.Join(names, ","))
	}

	// The transport policy is sent only on request, as it binds the whole
	// host name in every browser that receives it (ADR-0243).
	hsts, err := server.HSTSValue(os.Getenv("OT_HSTS_MAX_AGE"))
	if err != nil {
		log.Error("OT_HSTS_MAX_AGE is unusable", "err", err)
		return 1
	}
	if hsts != "" {
		if tlsConfig == nil && len(proxies) == 0 {
			log.Warn("OT_HSTS_MAX_AGE has no effect: no request arrives over HTTPS without -tls-cert or OT_TRUSTED_PROXIES")
		} else {
			log.Info("sending the transport policy over HTTPS", "strict-transport-security", hsts)
		}
	}

	// Process engines inside an organisation often have a certificate of
	// its own authority; the server trusts that authority for its calls to
	// engines only, and only on request (ADR-0245).
	engineRoots, err := certs.Roots(os.Getenv(engine.TLSCAVar))
	if err != nil {
		log.Error(engine.TLSCAVar+" is unusable", "err", err)
		return 1
	}
	if engineRoots != nil {
		log.Info("process engines are verified against the host's certificate authorities and those of "+engine.TLSCAVar, "file", os.Getenv(engine.TLSCAVar))
	}

	var links *server.LinkChecks
	switch v := os.Getenv("OT_LINKCHECK"); v {
	case "", "off":
	case "on":
		links = server.NewLinkChecks(linkcheck.New(linkcheck.Options{}))
		log.Info("link checking is on; space administrators may start a check of public web addresses")
	default:
		log.Error("OT_LINKCHECK is unusable", "value", v, "want", "on or off")
		return 1
	}

	// Reading what web pages say about themselves is an outgoing call,
	// off until an operator switches it on (ADR-0208); pages in the
	// server's own network are read only when allowed besides.
	var previews *server.LinkPreviews
	switch v := os.Getenv("OT_LINK_PREVIEWS"); v {
	case "", "off":
	case "on":
		opts := linkpreview.Options{}
		switch p := os.Getenv("OT_LINK_PREVIEWS_ALLOW_PRIVATE"); p {
		case "", "off":
		case "on":
			opts.Allowed = func(netip.Addr) bool { return true }
			log.Warn("link previews may read pages in the server's own network")
		default:
			log.Error("OT_LINK_PREVIEWS_ALLOW_PRIVATE is unusable", "value", p, "want", "on or off")
			return 1
		}
		previews = server.NewLinkPreviews(linkpreview.New(opts))
		log.Info("link previews are on; the server reads what web pages say about themselves for editors")
	default:
		log.Error("OT_LINK_PREVIEWS is unusable", "value", v, "want", "on or off")
		return 1
	}

	registration := false
	switch v := os.Getenv("OT_OAUTH_DYNAMIC_REGISTRATION"); v {
	case "", "off":
	case "on":
		registration = true
		log.Info("dynamic OAuth client registration is open; applications that register themselves are marked so on the consent page")
	default:
		log.Error("OT_OAUTH_DYNAMIC_REGISTRATION is unusable", "value", v, "want", "on or off")
		return 1
	}

	feeds := false
	switch v := os.Getenv("OT_CALENDAR_FEEDS"); v {
	case "", "off":
	case "on":
		feeds = true
		log.Info("calendar feeds are on; a saved calendar view may be subscribed to at an address read without signing in")
	default:
		log.Error("OT_CALENDAR_FEEDS is unusable", "value", v, "want", "on or off")
		return 1
	}

	albumLinks := false
	switch v := os.Getenv("OT_ALBUM_LINKS"); v {
	case "", "off":
	case "on":
		albumLinks = true
		log.Info("album links are on; a folder or collection of the album may be shown at an address read without signing in")
	default:
		log.Error("OT_ALBUM_LINKS is unusable", "value", v, "want", "on or off")
		return 1
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Error("cannot listen", "addr", *addr, "err", err)
		return 1
	}
	var redirectLn net.Listener
	if *redirectAddr != "" {
		if redirectLn, err = net.Listen("tcp", *redirectAddr); err != nil {
			log.Error("cannot listen", "addr", *redirectAddr, "err", err)
			return 1
		}
	}
	providers, err := ssoFromEnv(os.Getenv)
	if err != nil {
		log.Error("single sign-on is misconfigured", "err", err)
		return 1
	}
	for _, p := range providers {
		log.Info("single sign-on enabled", "provider", p.ID(), "issuer", p.Issuer(), "domains", strings.Join(p.Domains(), ","))
		if p.Kind() == "google" && len(p.Domains()) == 0 {
			log.Warn("any Google account may sign in and gets an account without roles; set OT_GOOGLE_DOMAINS to your domains")
		}
	}
	live := server.NewCollab(db)
	liveCtx, stopLive := context.WithCancel(ctx)
	liveDone := make(chan struct{})
	go func() { runCollab(liveCtx, live, time.NewTicker(collabTick).C); close(liveDone) }()
	// Runs before the data directory closes: open drafts are committed.
	defer func() { stopLive(); <-liveDone }()
	boards := server.NewWhiteboards(db, live, log)
	boardsCtx, stopBoards := context.WithCancel(ctx)
	boardsDone := make(chan struct{})
	go func() { runWhiteboards(boardsCtx, boards, time.NewTicker(whiteboardTick).C); close(boardsDone) }()
	// Runs before the data directory closes: unsaved scenes are written.
	defer func() { stopBoards(); <-boardsDone }()
	notifier, every, err := notifierFromEnv(os.Getenv)
	if err != nil {
		log.Error("message delivery is misconfigured", "err", err)
		return 1
	}
	st := notifier.Status()
	log.Info("message delivery", "mail", st.Mail, "mail-host", st.MailHost, "public-url", st.PublicURL, "digest", every)
	messages := server.NewMessenger(notifier, db, log, every)
	if every > 0 {
		digests := time.NewTicker(every)
		defer digests.Stop()
		digestCtx, stopDigest := context.WithCancel(ctx)
		digestDone := make(chan struct{})
		go func() { messages.Run(digestCtx, digests.C); close(digestDone) }()
		// Runs before the data directory closes.
		defer func() { stopDigest(); <-digestDone; messages.Wait() }()
	}
	// Automatic backups (ADR-0073) follow the schedule set under
	// Administration; a backup running at shutdown is abandoned before the
	// data directory closes, and the destination keeps no half of it.
	backups := autobackup.New(db, os.Getenv, buildinfo.Get().String(), log)
	backupCtx, stopBackups := context.WithCancel(ctx)
	backupDone := make(chan struct{})
	go func() { backups.Loop(backupCtx); close(backupDone) }()
	defer func() { stopBackups(); <-backupDone; backups.Close() }()
	// The scan for sensitive data is done ahead, in the background, so the
	// first page after a start does not wait for it (ADR-0081).
	go db.WarmUp(ctx)
	// Connectors keep catalog spaces in step with their sources, such as
	// opendata.swiss, on the schedules set under Administration (ADR-0077).
	catalog := connector.New(db, log)
	catalogCtx, stopCatalog := context.WithCancel(ctx)
	catalogDone := make(chan struct{})
	go func() { catalog.Loop(catalogCtx); close(catalogDone) }()
	defer func() { stopCatalog(); <-catalogDone; catalog.Close() }()
	// The user tasks of process engines become linked tasks by the rules
	// set under Administration, read every minute (ADR-0151).
	// People connect their accounts to the engines by OAuth, through this
	// server's registration there, coming back to OT_PUBLIC_URL; who sees
	// a linked task is read from each one's own task list.
	engineClient := engine.NewClientTrusting(os.Getenv, engineRoots)
	engines := engine.NewReader(nil, engineClient)
	connect := engineauth.NewBroker(db.Connections, engines, engineClient, os.Getenv, notifier.PublicURL())
	connect.OnEnded(server.RecordEnded(db))
	taskLinks := tasklink.New(db, engines, log).WithGrants(connect)
	linksCtx, stopLinks := context.WithCancel(ctx)
	linksDone := make(chan struct{})
	go func() { taskLinks.Loop(linksCtx); close(linksDone) }()
	defer func() { stopLinks(); <-linksDone }()
	// The free space of the data directory is measured every few minutes;
	// below the thresholds administrators are told, uploads refused and,
	// at the floor, the wiki only reads (ADR-0150).
	disk := server.NewDiskWatch(db, messages, log)
	diskCtx, stopDisk := context.WithCancel(ctx)
	diskDone := make(chan struct{})
	go func() { disk.Loop(diskCtx); close(diskDone) }()
	defer func() { stopDisk(); <-diskDone }()
	// People's calendars of other services (ADR-0174): read with the
	// guarded client; Google through the client of single sign-on, when
	// it and the public address are set.
	var google *extcal.Google
	if public := notifier.PublicURL(); public != "" {
		google = extcal.NewGoogle(os.Getenv("OT_GOOGLE_CLIENT_ID"), os.Getenv("OT_GOOGLE_CLIENT_SECRET"), strings.TrimSuffix(public, "/")+server.GoogleCalendarCallback)
	}
	calendars := extcal.NewReader(db.Calendars, server.CalendarClient(os.Getenv), google)
	calendarsPrivate := os.Getenv(extcal.AllowPrivateVar) == "on"
	if calendarsPrivate {
		log.Info("people's calendars may be read in the server's own network", "variable", extcal.AllowPrivateVar)
	}
	// The album's photo management (ADR-0177): Google Photos through its
	// picker with the Google client of single sign-on, when it is turned
	// on and the public address is set; shared iCloud albums and map
	// tiles as the environment says.
	var photosGoogle *photosource.Google
	if public := notifier.PublicURL(); public != "" && os.Getenv(server.PhotosGoogleVar) == "on" {
		photosGoogle = photosource.NewGoogle(os.Getenv("OT_GOOGLE_CLIENT_ID"), os.Getenv("OT_GOOGLE_CLIENT_SECRET"), strings.TrimSuffix(public, "/")+server.GooglePhotosCallback, server.PhotoClient(os.Getenv, ""))
	}
	photos := server.NewPhotos(os.Getenv, photosGoogle)
	if os.Getenv(server.PhotosGoogleVar) == "on" && photos.Google == nil {
		log.Warn("imports from Google Photos are turned on but not set up: they need OT_GOOGLE_CLIENT_ID, OT_GOOGLE_CLIENT_SECRET and OT_PUBLIC_URL", "variable", server.PhotosGoogleVar)
	}
	// File shares fill the album folders bound to them, on the schedules
	// set under Administration (ADR-0197).
	shares := server.NewShares(os.Getenv)
	routes := server.Routes(server.Deps{UI: web.FS(), DB: db, Log: log, SSO: providers, Collab: live, Whiteboards: boards, LinkCheck: links, LinkPreviews: previews, Messages: messages, OAuthRegistration: registration, CalendarFeeds: feeds, AlbumLinks: albumLinks, Calendars: calendars, CalendarAllowPrivate: calendarsPrivate, Backups: backups, Connectors: catalog, Engines: engines, TaskLinks: taskLinks, Connect: connect, Disk: disk, Photos: photos, Shares: shares})
	sharesCtx, stopShares := context.WithCancel(ctx)
	sharesDone := make(chan struct{})
	go func() { shares.Loop(sharesCtx); close(sharesDone) }()
	defer func() { stopShares(); <-sharesDone }()
	handler := server.BehindProxies(proxies, server.WithHSTS(hsts, server.WithPublicURL(notifier.PublicURL(), server.Handler(routes, db.Accounts))))
	if err := serveWithRedirect(ctx, ln, handler, tlsConfig, redirectLn, httpsPort(notifier.PublicURL()), log); err != nil {
		log.Error("server failed", "err", err)
		return 1
	}
	return 0
}

// httpsPort is the port readers reach HTTPS at when it is not the
// standard one: the port OT_PUBLIC_URL names, if it is an https address
// that names one. The port of -addr does not tell, as a container
// publishes it under another.
func httpsPort(public string) string {
	u, err := url.Parse(public)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	return u.Port()
}

// serveWithRedirect serves h on ln and, given redirectLn, the redirect to
// HTTPS on it (ADR-0243). The two stop together: a
// server that answers on only one of its addresses is worse than one that
// stopped.
func serveWithRedirect(ctx context.Context, ln net.Listener, h http.Handler, tlsConfig *tls.Config, redirectLn net.Listener, httpsPort string, log *slog.Logger) error {
	if redirectLn == nil {
		return server.Serve(ctx, ln, h, tlsConfig, log)
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	errc := make(chan error, 2)
	log.Info("redirecting plain HTTP to HTTPS", "addr", redirectLn.Addr().String(), "https-port", cmp.Or(httpsPort, "443"))
	go func() { errc <- server.Serve(ctx, redirectLn, server.RedirectToHTTPS(httpsPort), nil, log) }()
	go func() { errc <- server.Serve(ctx, ln, h, tlsConfig, log) }()
	err := <-errc
	stop()
	return errors.Join(err, <-errc)
}

// applyBudgets puts the resource budgets from the environment in force
// (ADR-0015). A value that cannot be used is logged and leaves the default;
// it never stops the server.
func applyBudgets(getenv func(string) string, log *slog.Logger) {
	b, problems := budget.FromEnv(getenv)
	for _, p := range problems {
		log.Warn("ignoring a budget", "problem", p)
	}
	if changed := b.Changed(); len(changed) > 0 {
		log.Info("budgets changed from their defaults", "budgets", strings.Join(changed, " "))
	}
	budget.Set(b)
}

// ensureAdmin creates the first administrator on the first start (ADR-0013):
// OT_ADMIN_USERNAME (default "admin") with OT_ADMIN_PASSWORD, or with a
// generated password that is logged this once. When admin is held only by
// IDs no account has, it warns and gives the role only to the account
// OT_ADMIN_USERNAME names, when it is set
// (ADR-0258).
func ensureAdmin(db *storage.DB, log *slog.Logger) error {
	named := os.Getenv("OT_ADMIN_USERNAME")
	username := named
	if username == "" {
		username = "admin"
	}
	b, err := db.EnsureAdmin(username, os.Getenv("OT_ADMIN_PASSWORD"))
	switch {
	case err != nil:
		return err
	case len(b.WithoutAccount) > 0 && named == "":
		log.Warn("no holder of the administrator role has an account, so nobody can administer the installation; "+
			"set OT_ADMIN_USERNAME to an existing account and start again to give it the role",
			"holders", strings.Join(b.WithoutAccount, " "))
	case len(b.WithoutAccount) > 0:
		u, err := db.RestoreAdmin(named)
		if err != nil {
			log.Warn("no holder of the administrator role has an account, and the role was not given: "+err.Error(),
				"holders", strings.Join(b.WithoutAccount, " "))
			return nil
		}
		log.Warn("no holder of the administrator role had an account; gave the administrator role to the account the operator named",
			"username", u.Username, "holders", strings.Join(b.WithoutAccount, " "))
	case b.Password != "":
		log.Warn("created the first administrator with a generated password; it is shown only now, change it after the first login",
			"username", b.User.Username, "password", b.Password)
	case b.Created:
		log.Info("created the first administrator", "username", b.User.Username)
	}
	return nil
}

// collabTick is how often idle locks of live sessions are checked.
const collabTick = 5 * time.Second

// runCollab lapses idle locks of live sessions (ADR-0010) on every tick.
// When ctx ends it shuts the sessions down, committing open drafts, so the
// server's graceful shutdown is not held up by event streams.
func runCollab(ctx context.Context, hub *collab.Hub, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			hub.Shutdown()
			return
		case <-tick:
			hub.Tick()
			// A commit in a live session may have restricted its item
			// (ADR-0040); participants who may no longer read it leave.
			hub.Revalidate()
		}
	}
}

// whiteboardTick is how often live whiteboards are checked for locks to
// lapse and scenes to save.
const whiteboardTick = 2 * time.Second

// runWhiteboards keeps the live whiteboards (ADR-0169) on every tick: idle
// locks lapse, keepers are asked for checkpoints, scenes nobody can draw
// are saved. When ctx ends it shuts them down, writing what is unsaved.
func runWhiteboards(ctx context.Context, hub *whiteboard.Hub, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			hub.Shutdown()
			return
		case <-tick:
			hub.Tick()
		}
	}
}

// expireAudit removes audit entries past their retention (ADR-0029) on
// every tick until ctx ends; Open already did so at the start.
func expireAudit(ctx context.Context, db *storage.DB, log *slog.Logger, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick:
			n, err := db.ExpireAudit(now)
			switch {
			case err != nil:
				log.Error("audit entries not expired", "err", err)
			case n > 0:
				log.Info("expired audit entries", "removed", n)
			}
		}
	}
}

// albumCleanHour is the hour of the server's local time (TZ, UTC in the
// container unless set) at which the automatic clean-up of older versions
// of pictures runs (ADR-0105): a fixed hour, so restarts do not move or
// skip it.
const albumCleanHour = 3

// nextAt returns the first time at hour:00 in now's location after now.
func nextAt(now time.Time, hour int) time.Time {
	at := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	if !at.After(now) {
		at = time.Date(now.Year(), now.Month(), now.Day()+1, hour, 0, 0, 0, now.Location())
	}
	return at
}

// dailyAt sends the time once a day at hour:00 local time, until ctx ends.
func dailyAt(ctx context.Context, hour int, now func() time.Time) <-chan time.Time {
	ch := make(chan time.Time)
	go func() {
		for {
			t := time.NewTimer(nextAt(now(), hour).Sub(now()))
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case at := <-t.C:
				select {
				case ch <- at:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return ch
}

// cleanAlbum removes, once a day at albumCleanHour while the album's
// default says automatic, the older versions of pictures their rules do
// not keep (ADR-0104, ADR-0105).
func cleanAlbum(ctx context.Context, db *storage.DB, log *slog.Logger, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick:
			if !db.Site.AlbumRetention().Automatic {
				continue
			}
			done, err := server.CleanAlbum(db, item.RetentionActor, now)
			switch {
			case err != nil:
				log.Error("older versions of pictures not cleaned up", "err", err)
			case len(done) > 0:
				log.Info("cleaned up older versions of pictures", "pictures", len(done))
			}
		}
	}
}

// trashEmptyHour is the hour of the server's local time at which overdue
// items of the trash are removed, an hour after the album's clean-up.
const trashEmptyHour = albumCleanHour + 1

// emptyTrash removes for good, once a day at trashEmptyHour while the
// trash's retention period is automatic, what has lain in the trash
// longer than the period (ADR-0270).
func emptyTrash(ctx context.Context, db *storage.DB, log *slog.Logger, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick:
			entries, items, err := server.EmptyTrash(db, item.TrashActor, now, false)
			switch {
			case err != nil:
				log.Error("overdue items of the trash not removed", "err", err)
			case entries > 0:
				log.Info("removed overdue items of the trash", "entries", entries, "items", items)
			}
		}
	}
}

// conversationExpireHour is the hour of the server's local time at which
// direct messages past their retention are removed, an hour after the
// trash is emptied.
const conversationExpireHour = trashEmptyHour + 1

// expireConversations removes for good, once a day at
// conversationExpireHour, what the retention rule of direct messages
// removes (ADR-draft-direct-messages).
func expireConversations(ctx context.Context, db *storage.DB, log *slog.Logger, tick <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick:
			days, convs, err := server.ExpireConversations(db, item.ConversationActor, now)
			switch {
			case err != nil:
				log.Error("direct messages past their retention not removed", "err", err)
			case days+convs > 0:
				log.Info("removed direct messages past their retention", "days", days, "conversations", convs)
			}
		}
	}
}

// notifierFromEnv configures message delivery (ADR-0064). Mail is sent
// when OT_SMTP_HOST is set; links in messages and the password reset by
// mail need OT_PUBLIC_URL. OT_DIGEST_MINUTES sets how often the digest
// of notifications goes out, 15 by default, 0 for never.
// OT_WEBHOOKS_PRIVATE=on lets webhooks reach addresses in private
// networks, for a chat server in the intranet.
func notifierFromEnv(getenv func(string) string) (*notify.Notifier, time.Duration, error) {
	cfg := notify.Config{PublicURL: getenv("OT_PUBLIC_URL")}
	switch v := getenv("OT_WEBHOOKS_PRIVATE"); v {
	case "", "off":
	case "on":
		// Private networks, never loopback or link-local (where cloud
		// metadata services answer).
		cfg.AllowedHook = func(a netip.Addr) bool { return a.Unmap().IsGlobalUnicast() }
	default:
		return nil, 0, fmt.Errorf("OT_WEBHOOKS_PRIVATE is %q, want on or off", v)
	}
	if host := getenv("OT_SMTP_HOST"); host != "" {
		security := getenv("OT_SMTP_SECURITY")
		if security == "" {
			security = notify.SecurityStartTLS
		}
		port := 587
		if security == notify.SecurityTLS {
			port = 465
		}
		if v := getenv("OT_SMTP_PORT"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, 0, fmt.Errorf("OT_SMTP_PORT is %q, want a number", v)
			}
			port = n
		}
		cfg.Mail = &notify.MailConfig{Host: host, Port: port, Security: security, Username: getenv("OT_SMTP_USERNAME"),
			Password: getenv("OT_SMTP_PASSWORD"), From: getenv("OT_SMTP_FROM")}
	}
	every := 15 * time.Minute
	if v := getenv("OT_DIGEST_MINUTES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, 0, fmt.Errorf("OT_DIGEST_MINUTES is %q, want minutes from 0", v)
		}
		every = time.Duration(n) * time.Minute
	}
	n, err := notify.New(cfg)
	return n, every, err
}

// ssoFromEnv configures single sign-on (ADR-0030, ADR-0066): any of a
// generic OpenID Connect provider (OT_OIDC_*), Microsoft Entra ID
// (OT_ENTRA_*) and Google (OT_GOOGLE_*), offered in that order. The
// callback address is OT_OIDC_REDIRECT_URL, else OT_PUBLIC_URL with
// /api/oidc/callback; it is the same for every provider. Client secrets
// come from the environment only, never a flag.
func ssoFromEnv(getenv func(string) string) ([]*sso.Provider, error) {
	redirect := getenv("OT_OIDC_REDIRECT_URL")
	if redirect == "" && getenv("OT_PUBLIC_URL") != "" {
		redirect = strings.TrimRight(getenv("OT_PUBLIC_URL"), "/") + "/api/oidc/callback"
	}
	domains := func(v string) []string {
		var out []string
		for _, d := range strings.Split(v, ",") {
			if d = strings.TrimSpace(d); d != "" {
				out = append(out, d)
			}
		}
		return out
	}
	var cfgs []sso.Config
	if issuer := getenv("OT_OIDC_ISSUER"); issuer != "" {
		cfgs = append(cfgs, sso.Config{ID: "sso", Issuer: issuer, ClientID: getenv("OT_OIDC_CLIENT_ID"), ClientSecret: getenv("OT_OIDC_CLIENT_SECRET"),
			Name: getenv("OT_OIDC_NAME"), Domains: domains(getenv("OT_OIDC_DOMAINS"))})
	}
	if tenant := getenv("OT_ENTRA_TENANT_ID"); tenant != "" || getenv("OT_ENTRA_CLIENT_ID") != "" {
		// The issuer of a tenant's v2.0 endpoint names its ID; a domain
		// name or "common" would not match the issuer in its tokens.
		if !entraTenant.MatchString(tenant) {
			return nil, fmt.Errorf("OT_ENTRA_TENANT_ID must be the tenant's ID (a GUID such as 72f988bf-86f1-41af-91ab-2d7cd011db47), not %q", tenant)
		}
		cfgs = append(cfgs, sso.Config{ID: "entra", Kind: "microsoft", Name: "Microsoft",
			Issuer:   "https://login.microsoftonline.com/" + strings.ToLower(tenant) + "/v2.0",
			ClientID: getenv("OT_ENTRA_CLIENT_ID"), ClientSecret: getenv("OT_ENTRA_CLIENT_SECRET"),
			Domains: domains(getenv("OT_ENTRA_DOMAINS")), UsernameIsVerified: true})
	}
	if id := getenv("OT_GOOGLE_CLIENT_ID"); id != "" {
		cfgs = append(cfgs, sso.Config{ID: "google", Kind: "google", Name: "Google", Issuer: "https://accounts.google.com",
			ClientID: id, ClientSecret: getenv("OT_GOOGLE_CLIENT_SECRET"), Domains: domains(getenv("OT_GOOGLE_DOMAINS"))})
	}
	var out []*sso.Provider
	for _, c := range cfgs {
		if c.ID != "sso" && c.ClientSecret == "" {
			return nil, fmt.Errorf("%s: the client secret is required", c.Name)
		}
		c.RedirectURL = redirect
		p, err := sso.New(c, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.ID, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// entraTenant is a tenant ID.
var entraTenant = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// defaultDataDir is relative to the working directory, so a binary started
// from a terminal keeps its data next to where it was started.
const defaultDataDir = "data"

// check verifies that a data directory's log is intact and replays, without
// locking or changing it.
func check(args []string, stdout, stderr io.Writer) int {
	fs := newFlags("check", stderr)
	dataDir := fs.String("data-dir", defaultDataDir, "directory holding the event log")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	rec, err := storage.Inspect(*dataDir)
	if err != nil {
		fmt.Fprintln(stderr, "check:", err)
		return 1
	}
	fmt.Fprintf(stdout, "ok: %d events in %d batches\n", rec.Events, rec.Batches)
	if rec.Erased > 0 {
		fmt.Fprintf(stdout, "%d events have erased content (purged or redacted items)\n", rec.Erased)
	}
	if rec.Torn > 0 {
		fmt.Fprintf(stdout, "an interrupted write of %d bytes at the end will be dropped on the next start\n", rec.Torn)
	}
	return 0
}

// restore unpacks a backup into a new data directory: one made through
// POST /api/backup (ADR-0034), or an automatic one with the backups it
// builds on (ADR-0073). The passphrase comes from OT_BACKUP_PASSPHRASE or
// a file, never from a flag, which would show in the process list and the
// shell history.
func restore(args []string, stdout, stderr io.Writer) int {
	fs := newFlags("restore", stderr)
	var from fileFlags
	fs.Var(&from, "from", "a backup file, repeated for a full backup and the incremental ones after it, or a directory or remote destination of automatic backups (https://, s3://, ftps://, sftp://; credentials from the environment as for the server)")
	at := fs.String("at", "", "with -from a directory or destination: the backup to restore, by file name (default: the newest)")
	dataDir := fs.String("data-dir", defaultDataDir, "the new data directory; must not exist or be empty")
	passFile := fs.String("passphrase-file", "", "file whose first line is the passphrase (default: $OT_BACKUP_PASSPHRASE)")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	if len(from) == 0 {
		fmt.Fprintln(stderr, "restore: -from is required")
		return 2
	}
	pass, err := backupPassphrase(*passFile)
	if err != nil {
		fmt.Fprintln(stderr, "restore:", err)
		return 1
	}
	if pass == "" {
		fmt.Fprintln(stderr, "restore: set OT_BACKUP_PASSPHRASE or -passphrase-file")
		return 2
	}
	chain, paths, err := backupChain(from, *at)
	if err != nil {
		fmt.Fprintln(stderr, "restore:", err)
		return 1
	}
	m, err := backup.RestoreChain(chain, pass, *dataDir)
	if err != nil {
		fmt.Fprintln(stderr, "restore:", err)
		return 1
	}
	if len(paths) > 1 {
		fmt.Fprintf(stdout, "applied %d backups: %s\n", len(paths), strings.Join(paths, ", "))
	}
	fmt.Fprintf(stdout, "restored a backup of %s (%s) into %s\n", m.Created.Format(time.RFC3339), m.Build, *dataDir)
	return 0
}

// backupPassphrase is the passphrase of backups: the first line of file,
// or OT_BACKUP_PASSPHRASE when no file is named.
func backupPassphrase(file string) (string, error) {
	if file == "" {
		return os.Getenv("OT_BACKUP_PASSPHRASE"), nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimRight(line, "\r"), nil
}

// backupChain opens the backups to restore, in order: backup files, or a
// directory or remote destination of automatic backups with the one at
// names (default: the newest) and the backups it builds on.
func backupChain(from []string, at string) ([]backup.Source, []string, error) {
	var paths []string
	var chain []backup.Source
	if _, isDir := dest.Directory(from[0]); len(from) == 1 && !isDir && dest.Check(from[0]) == nil {
		// A remote destination of automatic backups (ADR-0073), with its
		// credentials from the environment as for the server.
		tg, err := dest.Open(from[0], os.Getenv)
		var names []string
		if err == nil {
			names, err = tg.List(context.Background())
		}
		if err == nil {
			paths, err = pickChain(names, at, from[0])
		}
		if err != nil {
			return nil, nil, err
		}
		for _, name := range paths {
			chain = append(chain, func() (io.ReadCloser, error) { return tg.Open(context.Background(), name) })
		}
		return chain, paths, nil
	}
	paths, err := chainOf(from, at)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range paths {
		chain = append(chain, func() (io.ReadCloser, error) { return os.Open(p) })
	}
	return chain, paths, nil
}

// fileFlags collects repeated -from values.
type fileFlags []string

func (f *fileFlags) String() string { return strings.Join(*f, ",") }

func (f *fileFlags) Set(v string) error {
	*f = append(*f, v)
	return nil
}

// chainOf names the files to restore, in order. Several files are taken
// as given. A directory gives the newest automatic backup in it, or the
// one at names, with the backups it builds on; so does an incremental
// backup given alone, from its own directory.
func chainOf(from []string, at string) ([]string, error) {
	if len(from) > 1 {
		if at != "" {
			return nil, errors.New("-at goes with -from a directory")
		}
		return from, nil
	}
	dir, want := from[0], at
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		if at != "" {
			return nil, errors.New("-at goes with -from a directory")
		}
		n, ok := backup.ParseName(filepath.Base(dir))
		if !ok || n.Seq == 0 {
			return from, nil
		}
		dir, want = filepath.Dir(dir), n.File
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	picked, err := pickChain(names, want, dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, name := range picked {
		paths = append(paths, filepath.Join(dir, name))
	}
	return paths, nil
}

// pickChain names the backups to restore among the files of a
// destination, in order: the newest backup, or the one want names, with
// the backups it builds on.
func pickChain(names []string, want, dir string) ([]string, error) {
	versions := backup.Versions(names)
	if len(versions) == 0 {
		return nil, fmt.Errorf("%s holds no automatic backups", dir)
	}
	v, upTo := versions[len(versions)-1], -1
	if want != "" {
		for _, c := range versions {
			for i, b := range c.Backups {
				if b.File == want {
					v, upTo = c, i
				}
			}
		}
		if upTo < 0 {
			return nil, fmt.Errorf("%s is not an automatic backup in %s", want, dir)
		}
	} else {
		upTo = len(v.Backups) - 1
	}
	var out []string
	for i, b := range v.Backups[:upTo+1] {
		if b.Seq != i {
			return nil, fmt.Errorf("the backups before %s are not all in %s; backup %d of its chain is missing", v.Backups[upTo].File, dir, i)
		}
		out = append(out, b.File)
	}
	return out, nil
}

// healthcheck lets a container runtime probe the server without a shell or
// curl in the image.
// mcpStdio is the MCP adapter for a local agent process (ADR-0012): one
// JSON-RPC message per line on in, the answers on out. Every tool call is a
// request to the server at -url with the API token in OT_TOKEN; the token
// is read from the environment, not a flag, so it does not show in the
// process list.
func mcpStdio(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	fs := newFlags("mcp", stderr)
	url := fs.String("url", "http://127.0.0.1:8080", "the server's base URL")
	caFile := fs.String("tls-ca", os.Getenv("OT_TLS_CA"), "PEM file of certificate authorities to trust besides the host's, for a server whose certificate an organisation's own authority signed (default: $OT_TLS_CA)")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	token := strings.TrimSpace(os.Getenv("OT_TOKEN"))
	if token == "" {
		fmt.Fprintln(stderr, "mcp: set OT_TOKEN to an API token (POST /api/tokens); the agent acts with its rights")
		return 2
	}
	// A bundle that cannot be used stops the adapter here, where the agent
	// sees a process that did not start, not tool calls that all fail.
	transport, err := trusting(*caFile)
	if err != nil {
		fmt.Fprintln(stderr, "mcp: -tls-ca:", err)
		return 2
	}
	api := mcp.HTTPAPI{Base: *url, Header: http.Header{"Authorization": {"Bearer " + token}}}
	if transport != nil {
		api.Client = &http.Client{Timeout: 60 * time.Second, Transport: transport}
	}
	if err := mcp.Serve(ctx, api, in, out); err != nil {
		fmt.Fprintln(stderr, "mcp:", err)
		return 1
	}
	return 0
}

// trusting is the transport of a command that calls a server whose
// certificate may come from an organisation's own authority: it verifies
// against the host's authorities and those of caFile (ADR-0244).
// Without a file it is nil, the default transport.
func trusting(caFile string) (*http.Transport, error) {
	roots, err := certs.Roots(caFile)
	if err != nil || roots == nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return transport, nil
}

// fileList is a flag naming files: given several times, or once with the
// files separated by commas.
type fileList []string

func (l *fileList) String() string { return strings.Join(*l, ",") }

func (l *fileList) Set(v string) error {
	for _, f := range strings.Split(v, ",") {
		if f = strings.TrimSpace(f); f != "" {
			*l = append(*l, f)
		}
	}
	return nil
}

// tlsFiles are the certificate and key files to serve TLS with: those the
// flags name, or, where no flag names any, those of OT_TLS_CERT and
// OT_TLS_KEY. The flags replace the environment as a whole, so a pair is
// never made of one file from each.
func tlsFiles(certFiles, keyFiles fileList, getenv func(string) string) (chains, keys []string) {
	if len(certFiles) == 0 && len(keyFiles) == 0 {
		_ = certFiles.Set(getenv("OT_TLS_CERT"))
		_ = keyFiles.Set(getenv("OT_TLS_KEY"))
	}
	return certFiles, keyFiles
}

// probeURL is the liveness probe healthcheck asks: the one given, else the
// port the container image serves, over TLS when the server was given
// certificates.
func probeURL(given string, secure bool) string {
	switch {
	case given != "":
		return given
	case secure:
		return "https://127.0.0.1:8080/healthz"
	}
	return "http://127.0.0.1:8080/healthz"
}

func healthcheck(ctx context.Context, args []string, stderr io.Writer) int {
	fs := newFlags("healthcheck", stderr)
	url := fs.String("url", "", "liveness probe to query (default: http://127.0.0.1:8080/healthz, or https:// with -tls-cert)")
	timeout := fs.Duration("timeout", 3*time.Second, "how long to wait for an answer")
	var certFiles fileList
	fs.Var(&certFiles, "tls-cert", "the certificate files the server was given: an https probe then trusts exactly these certificates, at whatever address it asks (default: $OT_TLS_CERT)")
	caFile := fs.String("tls-ca", os.Getenv("OT_TLS_CA"), "without -tls-cert: PEM file of certificate authorities to trust besides the host's, for an https probe by the server's name (default: $OT_TLS_CA)")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	pinned, _ := tlsFiles(certFiles, nil, os.Getenv)
	client := http.DefaultClient
	if len(pinned) > 0 {
		cfg, err := certs.Pinned(pinned)
		if err != nil {
			fmt.Fprintln(stderr, "healthcheck:", err)
			return 2
		}
		client = &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}}
	} else {
		transport, err := trusting(*caFile)
		if err != nil {
			fmt.Fprintln(stderr, "healthcheck: -tls-ca:", err)
			return 2
		}
		if transport != nil {
			client = &http.Client{Transport: transport}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL(*url, len(pinned) > 0), nil)
	if err != nil {
		fmt.Fprintln(stderr, "healthcheck:", err)
		return 2
	}
	res, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(stderr, "healthcheck:", err)
		return 1
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(stderr, "healthcheck: status", res.Status)
		return 1
	}
	return 0
}
