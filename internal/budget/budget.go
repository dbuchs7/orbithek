// Package budget is the one place that names every resource budget of the
// server, and the one way to change them (ADR-0015).
//
// A budget bounds how much a caller can make the server hold or do at once:
// the size of a request body, the items of one page, the live editing
// sessions. Ceilings that are not budgets stay where they are, each for a
// reason: a security policy (failed logins before a throttle, the lifetime
// of an API token) is not an operator's memory setting; a limit that is
// part of a file format (the largest record of the event log, the work
// factor a backup header may demand) must not change between the server
// that wrote a file and the one that reads it. The test in this package
// fails when a new input ceiling appears without being one or the other.
//
// [FromEnv] reads one variable per field, OT_BUDGET_ plus the field name
// in upper snake case. A variable that is unset or empty leaves the
// default; one that is not a positive number in range is reported and
// leaves the default too, so a typo cannot remove a ceiling.
package budget

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
)

// Budgets is a complete set of resource budgets. Every field is a ceiling;
// build one with [Default] or [FromEnv].
type Budgets struct {
	// RequestBody is the largest JSON request body the API reads, in bytes.
	RequestBody int64
	// BodyRequestBytes is the largest JSON request body of a route that
	// carries the blocks of an item's body: creating an item with its body,
	// committing a body, adding blocks to it, the operations of a live
	// session, and every MCP message, which may carry a body for
	// commit_body. A long page does not fit the budget of an ordinary
	// request, which every other route keeps.
	BodyRequestBytes int64
	// PageItems is the largest page a listing returns.
	PageItems int
	// SearchQueryBytes and SearchQueryTerms bound one full-text search,
	// which scans the live state (ADR-0033).
	SearchQueryBytes int
	SearchQueryTerms int
	// QueryBytes and QueryTerms bound one query of the query language
	// (ADR-0136): its length, and its conditions, each value of a list
	// counted as one. A query is checked against every readable item.
	QueryBytes int
	QueryTerms int
	// LiveSessions, LiveClients and LiveBlocks bound live editing
	// (ADR-0010): sessions on the server, participants per session, and
	// blocks one session may hold.
	LiveSessions int
	LiveClients  int
	LiveBlocks   int
	// ConversationStreams and ConversationStreamsPerPerson bound the open
	// streams that tell people their conversations of direct messages
	// changed (ADR-draft-direct-messages): on the server, and per person.
	ConversationStreams          int
	ConversationStreamsPerPerson int
	// LoginTracked bounds the addresses and usernames the login throttle
	// remembers, so failed logins cannot exhaust memory.
	LoginTracked int
	// AccountRequests bounds the account requests waiting for an
	// administrator (ADR-0061).
	AccountRequests int
	// SpaceRequests bounds the requests for a room waiting for an
	// administrator, SpaceRequestsPerAccount those of one account
	// (ADR-0286).
	SpaceRequests           int
	SpaceRequestsPerAccount int
	// OAuthClients bounds the applications that registered themselves for
	// AI access (ADR-0068).
	OAuthClients int
	// SSOPending bounds the single sign-on logins begun and not finished.
	SSOPending int
	// LinkCheckLinks bounds the distinct web addresses one link check
	// calls (ADR-0039).
	LinkCheckLinks int
	// AttachmentBytes is the largest file one upload stores (ADR-0045).
	AttachmentBytes int64
	// AvatarBytes is the largest profile picture an account keeps
	// (ADR-0050); the browser scales a picture down before sending it.
	AvatarBytes int64
	// BrandingBytes is the largest logo, background image or font file of
	// the corporate design (ADR-0052).
	BrandingBytes int64
	// WordTemplateBytes is the largest Word template an administrator
	// uploads (ADR-0167); its parts may unpack to eight times as much.
	WordTemplateBytes int64
	// ExportRows is the largest list one CSV export writes (ADR-0071).
	ExportRows int
	// ChangesPage is the largest page of the change feed (ADR-0121).
	ChangesPage int
	// ChangesWait is the longest a request of the change feed is held
	// waiting for a change, in seconds (ADR-0121). It must stay below the
	// server's write timeout of 60 seconds.
	ChangesWait int
	// ChangesWaiting bounds the requests of the change feed held waiting
	// at once; beyond it, a request is answered without waiting.
	ChangesWaiting int
	// EngineResponseBytes is the most the server reads of one answer of a
	// process engine, such as a process's BPMN model (ADR-0129).
	EngineResponseBytes int64
	// EngineOpenTasks is the most open user tasks one round of a task
	// link reads from an engine (ADR-0151); beyond it, the round links the
	// first ones, ends none, and says so.
	EngineOpenTasks int
	// EngineConnectsPending bounds the connections of people to process
	// engines begun and not finished (ADR-0151).
	EngineConnectsPending int
	// MarkdownPictureBytes bounds the pictures one page written from a
	// Markdown file of a repository reads and holds, together (ADR-0138);
	// the pictures beyond it stay links.
	MarkdownPictureBytes int64
	// StarmapNodes bounds the nodes of one starmap of a space (ADR-0157):
	// items, pictures and labels together. Beyond it the map keeps the
	// space's items first and says it is truncated.
	StarmapNodes int
	// ImpactNodes bounds the nodes of one impact walk from an item
	// (ADR-0159), the start included, across every space. Beyond it the
	// walk keeps the nearest nodes and says it was cut.
	ImpactNodes int
	// NoteImportBytes, NoteImportFiles and NoteUnpackedBytes bound one
	// import of notes (ADR-0211): the uploaded ZIP archive, which the
	// server holds while it reads it, the files it may hold, and the bytes
	// all files read from it may hold unpacked, together, so a small
	// archive cannot unpack into much.
	NoteImportBytes   int64
	NoteImportFiles   int
	NoteUnpackedBytes int64
	// WhiteboardSessions, WhiteboardClients, WhiteboardElements and
	// WhiteboardSceneBytes bound live whiteboards (ADR-0169): sessions on
	// the server, clients per session (browsers and agents), elements one
	// session holds, deleted ones included, and the bytes of its elements
	// and images together. WhiteboardRequestBytes bounds one request of
	// operations, which may carry an image.
	WhiteboardSessions     int
	WhiteboardClients      int
	WhiteboardElements     int
	WhiteboardSceneBytes   int64
	WhiteboardRequestBytes int64
	// PictureFavourites bounds the pictures one person marks as favourites
	// in the album (ADR-0177).
	PictureFavourites int
	// PicturesHidden bounds the pictures one person hides from the
	// album's timeline, memories, map and people (ADR-0292).
	PicturesHidden int
	// FoldersHidden bounds the album folders one person hides
	// (ADR-0297).
	FoldersHidden int
	// AlbumLinks bounds the links to album folders one person keeps, and
	// AlbumLinksTotal those of the installation (ADR-0295).
	AlbumLinks      int
	AlbumLinksTotal int
	// ThumbnailPixels bounds the pixels of a picture the server decodes to
	// make a thumbnail (ADR-0177); a larger one is shown whole.
	// ThumbnailWorkers bounds how many thumbnails are made at once, and
	// ThumbnailCacheBytes the thumbnails kept in memory.
	ThumbnailPixels     int
	ThumbnailWorkers    int
	ThumbnailCacheBytes int64
	// AlbumZipPictures and AlbumZipBytes bound one ZIP archive of chosen
	// pictures (ADR-0177); AlbumPlaces bounds the pictures one map of the
	// album shows.
	AlbumZipPictures int
	AlbumZipBytes    int64
	AlbumPlaces      int
	// DuplicateChecks bounds the files one request asks the album's
	// duplicates for (ADR-0196); FingerprintReads the pictures stored
	// without a fingerprint that one request decodes to make one.
	DuplicateChecks  int
	FingerprintReads int
	// MapTileCacheBytes bounds the map tiles kept in memory (ADR-0177).
	MapTileCacheBytes int64
	// PlaceSearchCacheBytes bounds the answers of place searches kept in
	// memory (ADR-0181).
	PlaceSearchCacheBytes int64
	// PhotoImports bounds the imports from Google Photos and shared iCloud
	// albums the server holds at once, across all people (ADR-0177).
	PhotoImports int
	// VideoBytes is the largest video one upload stores, in the album or
	// in a text (ADR-0189); every other file keeps AttachmentBytes.
	// VideoTransferSeconds is how long the upload or download of a video
	// may take, beyond the server's usual minute.
	VideoBytes           int64
	VideoTransferSeconds int
	// HighlightRects bounds the rectangles one highlight in a PDF draws on
	// its page (ADR-0210): a selection over many lines makes one per line.
	HighlightRects int
	// LinkPreviewPageBytes bounds what the server reads of one web page
	// whose metadata or text it takes (ADR-0208), LinkPreviewImageBytes
	// the picture a page names, kept as a file of its item, and
	// LinkPreviewSeconds each of those requests, redirects included.
	// LinkPreviewsAtOnce bounds the pages and pictures read at once,
	// across all people, LinkPreviewBlocks the blocks one page's text
	// becomes.
	LinkPreviewPageBytes  int64
	LinkPreviewImageBytes int64
	LinkPreviewSeconds    int
	LinkPreviewsAtOnce    int
	LinkPreviewBlocks     int
	// ContextEntries bounds each list of an item's context (ADR-0207):
	// what refers to it, what shares its labels, and the daily notes that
	// name it. Beyond it a list keeps the first and says it was cut.
	ContextEntries int
	// ChildPages bounds the pages one list of child pages shows across
	// its levels (ADR-0239). Beyond it the
	// list keeps the upper levels whole and says it was cut.
	ChildPages int
	// DailyNoteDays bounds the days one listing of a person's daily notes
	// covers (ADR-0205), a year and a little more by default.
	DailyNoteDays int
	// ShareFiles bounds the files one file share shows in its album
	// folder (ADR-0197); a run that finds more takes the first in path
	// order. ShareWorkers bounds the files runs read at once, across all
	// shares.
	ShareFiles   int
	ShareWorkers int
	// SharePreviewBytes is the largest RAW of a file share a run reads
	// whole to make its preview from the JPEG the camera embedded; a larger
	// one keeps its symbol.
	SharePreviewBytes int64
}

// Default returns the budgets the server uses unless configured otherwise.
func Default() Budgets {
	return Budgets{
		RequestBody:                  64 << 10,
		BodyRequestBytes:             4 << 20,
		PageItems:                    500,
		SearchQueryBytes:             256,
		SearchQueryTerms:             10,
		QueryBytes:                   2048,
		QueryTerms:                   64,
		LiveSessions:                 1000,
		LiveClients:                  50,
		LiveBlocks:                   5000,
		ConversationStreams:          5000,
		ConversationStreamsPerPerson: 8,
		LoginTracked:                 100_000,
		AccountRequests:              100,
		SpaceRequests:                100,
		SpaceRequestsPerAccount:      3,
		OAuthClients:                 200,
		SSOPending:                   10_000,
		LinkCheckLinks:               500,
		AttachmentBytes:              25 << 20,
		AvatarBytes:                  256 << 10,
		BrandingBytes:                2 << 20,
		WordTemplateBytes:            10 << 20,
		ExportRows:                   10_000,
		ChangesPage:                  1000,
		ChangesWait:                  30,
		ChangesWaiting:               1000,
		EngineResponseBytes:          8 << 20,
		EngineOpenTasks:              20_000,
		EngineConnectsPending:        10_000,
		MarkdownPictureBytes:         50 << 20,
		StarmapNodes:                 600,
		ImpactNodes:                  1000,
		NoteImportBytes:              100 << 20,
		NoteImportFiles:              5000,
		NoteUnpackedBytes:            512 << 20,
		WhiteboardSessions:           200,
		WhiteboardClients:            20,
		WhiteboardElements:           20_000,
		WhiteboardSceneBytes:         48 << 20,
		WhiteboardRequestBytes:       8 << 20,
		PictureFavourites:            10_000,
		PicturesHidden:               50_000,
		FoldersHidden:                1_000,
		AlbumLinks:                   50,
		AlbumLinksTotal:              2_000,
		ThumbnailPixels:              60_000_000,
		ThumbnailWorkers:             2,
		ThumbnailCacheBytes:          64 << 20,
		AlbumZipPictures:             1000,
		AlbumZipBytes:                2 << 30,
		AlbumPlaces:                  5000,
		DuplicateChecks:              200,
		FingerprintReads:             100,
		MapTileCacheBytes:            32 << 20,
		PlaceSearchCacheBytes:        4 << 20,
		PhotoImports:                 200,
		VideoBytes:                   2 << 30,
		VideoTransferSeconds:         3600,
		HighlightRects:               200,
		LinkPreviewPageBytes:         2 << 20,
		LinkPreviewImageBytes:        5 << 20,
		LinkPreviewSeconds:           10,
		LinkPreviewsAtOnce:           8,
		LinkPreviewBlocks:            500,
		ContextEntries:               50,
		ChildPages:                   500,
		DailyNoteDays:                400,
		ShareFiles:                   100_000,
		ShareWorkers:                 2,
		SharePreviewBytes:            128 << 20,
	}
}

// EnvPrefix starts the name of every budget's environment variable.
const EnvPrefix = "OT_BUDGET_"

// Names returns the field names, in declaration order.
func Names() []string {
	t := reflect.TypeOf(Budgets{})
	out := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		out = append(out, t.Field(i).Name)
	}
	return out
}

// EnvVar returns the environment variable that sets a field.
func EnvVar(field string) string { return EnvPrefix + upperSnake(field) }

// FromEnv returns the defaults with every valid variable applied, and one
// message per variable that was set but not used.
func FromEnv(getenv func(string) string) (Budgets, []string) {
	b := Default()
	v := reflect.ValueOf(&b).Elem()
	var problems []string
	for i := range v.NumField() {
		key := EnvVar(v.Type().Field(i).Name)
		raw := strings.TrimSpace(getenv(key))
		if raw == "" {
			continue
		}
		n, err := strconv.ParseInt(raw, 10, 64)
		switch {
		case err != nil || n <= 0:
			problems = append(problems, fmt.Sprintf("%s=%q is not a positive number; keeping the default", key, raw))
		case v.Field(i).OverflowInt(n):
			problems = append(problems, fmt.Sprintf("%s=%q is too large; keeping the default", key, raw))
		default:
			v.Field(i).SetInt(n)
		}
	}
	return b, problems
}

// Changed returns "VARIABLE=value" for every budget that differs from its
// default, for the startup log.
func (b Budgets) Changed() []string {
	got, def := reflect.ValueOf(b), reflect.ValueOf(Default())
	var out []string
	for i := range got.NumField() {
		if got.Field(i).Int() != def.Field(i).Int() {
			out = append(out, fmt.Sprintf("%s=%d", EnvVar(got.Type().Field(i).Name), got.Field(i).Int()))
		}
	}
	return out
}

var current atomic.Pointer[Budgets]

// Get returns the budgets in force: the ones last passed to [Set], or the
// defaults.
func Get() Budgets {
	if b := current.Load(); b != nil {
		return *b
	}
	return Default()
}

// Set puts budgets in force for the whole process. The server calls it once
// at startup, before it serves; tests call it to try a smaller budget.
func Set(b Budgets) { current.Store(&b) }

// upperSnake turns a field name into upper snake case. A word starts at an
// upper-case letter after a lower-case one ("PageItems"), and at the last
// letter of an abbreviation followed by a lower-case one ("SSOPending").
func upperSnake(field string) string {
	upper := func(i int) bool { return i >= 0 && i < len(field) && field[i] >= 'A' && field[i] <= 'Z' }
	var b strings.Builder
	for i := range len(field) {
		if i > 0 && upper(i) && (!upper(i-1) || (i+1 < len(field) && !upper(i+1))) {
			b.WriteByte('_')
		}
		b.WriteByte(field[i])
	}
	return strings.ToUpper(b.String())
}
