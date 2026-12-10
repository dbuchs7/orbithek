package server

// The answers of routes whose handlers build them member by member
// (ADR-0282): each type names
// the members such an answer has and their types, so that the description
// can say them (ADR-0011). The handlers do not write these types yet; the
// tests hold every answer they see against them, so a member a handler
// adds without its type fails a test. A member that is itself built member
// by member is described as an object, without its members.

import (
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/autobackup"
	"github.com/dbuchs7/orbithek/internal/connector"
	"github.com/dbuchs7/orbithek/internal/engine"
	"github.com/dbuchs7/orbithek/internal/extcal"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/noteimport"
	"github.com/dbuchs7/orbithek/internal/notes"
	"github.com/dbuchs7/orbithek/internal/notify"
	"github.com/dbuchs7/orbithek/internal/site"
)

// listRequestsAnswer is what GET /api/account-requests answers.
type listRequestsAnswer struct {
	Requests []requestJSON `json:"requests"`
}

// albumAnswer is what GET /api/album answers.
type albumAnswer struct {
	Next      int            `json:"next"`
	Orderable bool           `json:"orderable"`
	Ordered   bool           `json:"ordered"`
	Pictures  []albumPicture `json:"pictures"`
	Total     int            `json:"total"`
}

// albumDuplicatesAnswer is what GET /api/album/duplicates answers.
type albumDuplicatesAnswer struct {
	Groups      []map[string]any `json:"groups"`
	Pending     int              `json:"pending"`
	SimilarBits int              `json:"similarBits"`
	Total       int              `json:"total"`
}

// albumFoldersAnswer is what GET /api/album/folders answers.
type albumFoldersAnswer struct {
	Collections []map[string]any `json:"collections"`
	Folders     []map[string]any `json:"folders"`
}

// googlePollAnswer is what GET /api/album/google/sessions/{id} answers.
type googlePollAnswer struct {
	Id           string           `json:"id"`
	Items        []map[string]any `json:"items"`
	Picked       bool             `json:"picked"`
	PollInterval int64            `json:"pollInterval"`
}

// photoImportsAnswer is what GET /api/album/imports answers.
type photoImportsAnswer struct {
	Connected bool   `json:"connected"`
	Credit    string `json:"credit"`
	Faces     bool   `json:"faces"`
	Google    bool   `json:"google"`
	Icloud    bool   `json:"icloud"`
	Places    bool   `json:"places"`
	Tiles     bool   `json:"tiles"`
}

// albumLabelsAnswer is what GET /api/album/labels answers.
type albumLabelsAnswer struct {
	Labels []map[string]any `json:"labels"`
	Total  map[string]any   `json:"total"`
}

// albumMonthsAnswer is what GET /api/album/months answers.
type albumMonthsAnswer struct {
	Months []map[string]any `json:"months"`
}

// albumTownsAnswer is what GET /api/album/towns answers.
type albumTownsAnswer struct {
	Credit  string     `json:"credit"`
	Date    string     `json:"date"`
	Towns   []townJSON `json:"towns"`
	Unnamed int        `json:"unnamed"`
}

// albumPeopleAnswer is what GET /api/album/people answers.
type albumPeopleAnswer struct {
	People []map[string]any `json:"people"`
}

// personSuggestionsAnswer is what GET /api/album/people/suggestions answers.
type personSuggestionsAnswer struct {
	Person      string           `json:"person"`
	Suggestions []map[string]any `json:"suggestions"`
	Total       int              `json:"total"`
}

// albumPlacesAnswer is what GET /api/album/places answers.
type albumPlacesAnswer struct {
	Credit    string           `json:"credit"`
	Places    []map[string]any `json:"places"`
	Tiles     bool             `json:"tiles"`
	Total     int              `json:"total"`
	Truncated bool             `json:"truncated"`
}

// albumRetentionAnswer is what GET /api/album/retention answers.
type albumRetentionAnswer struct {
	Settings site.AlbumRetention `json:"settings"`
}

// listAuditAnswer is what GET /api/audit answers.
type listAuditAnswer struct {
	Entries []audit.Entry `json:"entries"`
	Next    int           `json:"next"`
}

// autoBackupsAnswer is what GET /api/backups answers.
type autoBackupsAnswer struct {
	Defaults      site.Backup       `json:"defaults"`
	MaxVersions   int               `json:"maxVersions"`
	MinPassphrase int               `json:"minPassphrase"`
	PassphraseEnv string            `json:"passphraseEnv"`
	Settings      site.Backup       `json:"settings"`
	Status        autobackup.Status `json:"status"`
}

// changesAnswer is what GET /api/changes answers.
type changesAnswer struct {
	Changes []changeJSON `json:"changes"`
	Last    int          `json:"last"`
}

// commentFeedAnswer is what GET /api/comments answers.
type commentFeedAnswer struct {
	Comments []feedEntryJSON `json:"comments"`
	Next     int             `json:"next"`
}

// connectorsAnswer is what GET /api/connectors answers.
type connectorsAnswer struct {
	CkanValues []string         `json:"ckanValues"`
	Connectors []map[string]any `json:"connectors"`
	GitValues  []string         `json:"gitValues"`
	Kinds      []string         `json:"kinds"`
	Templates  []site.Connector `json:"templates"`
	Type       string           `json:"type"`
	Types      []map[string]any `json:"types"`
}

// connectorFormatsAnswer is what GET /api/connectors/{id}/formats answers.
type connectorFormatsAnswer struct {
	Formats []connector.FormatCount `json:"formats"`
}

// dailyDaysAnswer is what GET /api/daily answers.
type dailyDaysAnswer struct {
	Days      []string `json:"days"`
	MayCreate bool     `json:"mayCreate"`
	Space     string   `json:"space"`
}

// enginesAnswer is what GET /api/engines answers.
type enginesAnswer struct {
	Engines []engineJSON `json:"engines"`
	Kinds   []string     `json:"kinds"`
}

// clientMetadataAnswer is what GET /api/engines/client-metadata answers.
type clientMetadataAnswer struct {
	ClientId                    string         `json:"client_id"`
	ClientName                  string         `json:"client_name"`
	ClientUri                   string         `json:"client_uri"`
	GrantTypes                  []string       `json:"grant_types"`
	Jwks                        map[string]any `json:"jwks"`
	RedirectUris                []string       `json:"redirect_uris"`
	ResponseTypes               []string       `json:"response_types"`
	TokenEndpointAuthMethod     string         `json:"token_endpoint_auth_method"`
	TokenEndpointAuthSigningAlg string         `json:"token_endpoint_auth_signing_alg"`
}

// architecturesAnswer is what GET /api/engines/{id}/architectures answers.
type architecturesAnswer struct {
	Applications []engine.Application `json:"applications"`
	Engine       engineJSON           `json:"engine"`
}

// decisionsAnswer is what GET /api/engines/{id}/decisions answers.
type decisionsAnswer struct {
	Decisions []engine.Decision `json:"decisions"`
	Engine    engineJSON        `json:"engine"`
}

// decisionAnswer is what GET /api/engines/{id}/decisions/{decision} answers.
type decisionAnswer struct {
	Decision engine.DecisionModel `json:"decision"`
	Engine   engineJSON           `json:"engine"`
}

// formsAnswer is what GET /api/engines/{id}/forms answers.
type formsAnswer struct {
	Engine engineJSON    `json:"engine"`
	Forms  []engine.Form `json:"forms"`
}

// formAnswer is what GET /api/engines/{id}/forms/{form} answers.
type formAnswer struct {
	Engine engineJSON        `json:"engine"`
	Form   engine.FormSchema `json:"form"`
}

// processesAnswer is what GET /api/engines/{id}/processes answers.
type processesAnswer struct {
	Engine    engineJSON       `json:"engine"`
	Processes []engine.Process `json:"processes"`
}

// processAnswer is what GET /api/engines/{id}/processes/{process} answers.
type processAnswer struct {
	Diagram engine.Diagram `json:"diagram"`
	Engine  engineJSON     `json:"engine"`
}

// processFormsAnswer is what GET /api/engines/{id}/processes/{process}/forms answers.
type processFormsAnswer struct {
	Engine  engineJSON          `json:"engine"`
	Process engine.ProcessForms `json:"process"`
}

// operationsAnswer is what GET /api/engines/{id}/processes/{process}/operations answers.
type operationsAnswer struct {
	Operations engine.Operations `json:"operations"`
}

// publicLinksAnswer is what GET /api/engines/{id}/public-links answers.
type publicLinksAnswer struct {
	Engine engineJSON          `json:"engine"`
	Links  []engine.PublicLink `json:"links"`
}

// publicFormAnswer is what GET /api/engines/{id}/public-links/{link} answers.
type publicFormAnswer struct {
	Engine engineJSON        `json:"engine"`
	Form   engine.PublicForm `json:"form"`
}

// freshAnswer is what GET /api/engines/{id}/tasks-read answers.
type freshAnswer struct {
	Engine     map[string]string `json:"engine"`
	Fresh      freshJSON         `json:"fresh"`
	StaleAfter int               `json:"staleAfter"`
}

// listGroupsAnswer is what GET /api/groups answers.
type listGroupsAnswer struct {
	Groups []map[string]any `json:"groups"`
}

// searchGroupsAnswer is what GET /api/groups/search answers.
type searchGroupsAnswer struct {
	Groups []string `json:"groups"`
}

// findItemsAnswer is what GET /api/items answers.
type findItemsAnswer struct {
	Items []itemJSON     `json:"items"`
	Next  item.ID        `json:"next"`
	Total map[string]any `json:"total"`
}

// getItemAnswer is what GET /api/items/{ref} answers.
type getItemAnswer struct {
	Editable bool            `json:"editable"`
	Item     itemJSON        `json:"item"`
	May      map[string]bool `json:"may"`
}

// listAttachmentsAnswer is what GET /api/items/{ref}/attachments answers.
type listAttachmentsAnswer struct {
	Attachments []attachmentJSON `json:"attachments"`
}

// faceSuggestionsAnswer is what GET /api/items/{ref}/attachments/{id}/faces/suggestions answers.
type faceSuggestionsAnswer struct {
	Suggestions []suggestionJSON `json:"suggestions"`
}

// photoDataAnswer is what GET /api/items/{ref}/attachments/{id}/photo answers.
type photoDataAnswer struct {
	Photo    *item.Photo `json:"photo"`
	Recorded bool        `json:"recorded"`
}

// listCommentsAnswer is what GET /api/items/{ref}/comments answers.
type listCommentsAnswer struct {
	Comments []commentJSON  `json:"comments"`
	Next     item.ID        `json:"next"`
	Total    map[string]any `json:"total"`
}

// itemContextAnswer is what GET /api/items/{ref}/context answers.
type itemContextAnswer struct {
	Daily      []contextDailyJSON  `json:"daily"`
	More       map[string]bool     `json:"more"`
	References []contextRefJSON    `json:"references"`
	Shared     []contextSharedJSON `json:"shared"`
}

// embedsAnswer is what GET /api/items/{ref}/embeds answers.
type embedsAnswer struct {
	Embeds []embedJSON `json:"embeds"`
}

// historyAnswer is what GET /api/items/{ref}/history answers.
type historyAnswer struct {
	Events []eventJSON `json:"events"`
}

// impactAnswer is what GET /api/items/{ref}/impact answers.
type impactAnswer struct {
	Complete  bool             `json:"complete"`
	Depth     any              `json:"depth"`
	Direction string           `json:"direction"`
	Edges     []starEdgeJSON   `json:"edges"`
	Nodes     []impactNodeJSON `json:"nodes"`
	Space     string           `json:"space"`
	Start     string           `json:"start"`
	Truncated bool             `json:"truncated"`
}

// itemNotesAnswer is what GET /api/items/{ref}/notes answers.
type itemNotesAnswer struct {
	Notes []notes.Note `json:"notes"`
}

// itemOrderAnswer is what GET /api/items/{ref}/order answers.
type itemOrderAnswer struct {
	Order     []item.ID `json:"order"`
	Orderable bool      `json:"orderable"`
}

// relationsAnswer is what GET /api/items/{ref}/relations answers.
type relationsAnswer struct {
	Relations []relationJSON `json:"relations"`
}

// versionAnswer is what GET /api/items/{ref}/versions/{seq} answers.
type versionAnswer struct {
	Actor    string      `json:"actor"`
	At       time.Time   `json:"at"`
	Body     []blockJSON `json:"body"`
	Numbered bool        `json:"numbered"`
	Seq      int         `json:"seq"`
}

// kanbansAnswer is what GET /api/kanbans answers.
type kanbansAnswer struct {
	Kanbans []kanbanJSON `json:"kanbans"`
}

// listLabelsAnswer is what GET /api/labels answers.
type listLabelsAnswer struct {
	Labels     []map[string]any `json:"labels"`
	Pairs      []map[string]any `json:"pairs"`
	PairsTotal map[string]any   `json:"pairsTotal"`
	Total      map[string]any   `json:"total"`
}

// labelPageAnswer is what GET /api/labels/{label}/page answers.
type labelPageAnswer struct {
	Label     string    `json:"label"`
	Order     []item.ID `json:"order"`
	Orderable bool      `json:"orderable"`
	Page      itemJSON  `json:"page"`
}

// meAnswer is what GET /api/me answers.
type meAnswer struct {
	Admin      bool     `json:"admin"`
	Avatar     string   `json:"avatar"`
	Erasure    bool     `json:"erasure"`
	Inspection bool     `json:"inspection"`
	Language   string   `json:"language"`
	Languages  []string `json:"languages"`
	Password   bool     `json:"password"`
	Requests   int      `json:"requests"`
	Revision   string   `json:"revision"`
	// SpaceRequests and SpaceRequestsOpen are the requests for a room
	// waiting, for administrators, and whether one may ask (ADR-0286).
	SpaceRequests     int        `json:"spaceRequests"`
	SpaceRequestsOpen bool       `json:"spaceRequestsOpen"`
	Scope             auth.Scope `json:"scope"`
	User              userJSON   `json:"user"`
	Version           string     `json:"version"`
	Via               string     `json:"via"`
}

// accountCalendarsAnswer is what GET /api/me/calendar-accounts/{id}/calendars answers.
type accountCalendarsAnswer struct {
	Calendars []extcal.Remote `json:"calendars"`
}

// listAnswer is what GET /api/me/calendar-views answers.
type listAnswer struct {
	Feeds bool                `json:"feeds"`
	Views []auth.CalendarView `json:"views"`
}

// listAnswer2 is what GET /api/me/calendars answers.
type listAnswer2 struct {
	Accounts []extcal.Account `json:"accounts"`
	Enabled  bool             `json:"enabled"`
	Google   bool             `json:"google"`
	Sources  []extcal.Source  `json:"sources"`
}

// eventsAnswer is what GET /api/me/calendars/events answers.
type eventsAnswer struct {
	Enabled  bool         `json:"enabled"`
	Events   []shownEvent `json:"events"`
	Problems []any        `json:"problems"`
}

// listAnswer3 is what GET /api/me/engines answers.
type listAnswer3 struct {
	Engines []myEngineJSON `json:"engines"`
}

// myIdentitiesAnswer is what GET /api/me/identities answers.
type myIdentitiesAnswer struct {
	Password  bool             `json:"password"`
	Providers []map[string]any `json:"providers"`
}

// ownRolesAnswer is what GET /api/me/roles answers.
type ownRolesAnswer struct {
	Spaces []map[string]string `json:"spaces"`
	System []string            `json:"system"`
}

// listWatchesAnswer is what GET /api/me/watches answers.
type listWatchesAnswer struct {
	Watches []watchJSON `json:"watches"`
}

// myNotesAnswer is what GET /api/notes answers.
type myNotesAnswer struct {
	Notes []map[string]any `json:"notes"`
}

// notificationsAnswer is what GET /api/notifications answers.
type notificationsAnswer struct {
	Findings      map[string]any     `json:"findings"`
	Next          int                `json:"next"`
	Notifications []notificationJSON `json:"notifications"`
	Seen          int                `json:"seen"`
	Unread        int                `json:"unread"`
}

// listClientsAnswer is what GET /api/oauth/clients answers.
type listClientsAnswer struct {
	Clients      []clientJSON `json:"clients"`
	Mcp          string       `json:"mcp"`
	Origin       string       `json:"origin"`
	Registration bool         `json:"registration"`
}

// listGrantsAnswer is what GET /api/oauth/grants answers.
type listGrantsAnswer struct {
	Grants []map[string]any `json:"grants"`
}

// requestAnswer is what GET /api/oauth/request answers.
type requestAnswer struct {
	Client       map[string]any `json:"client"`
	RedirectHost string         `json:"redirect_host"`
}

// getOpenapiJsonAnswer is what GET /api/openapi.json answers.
type getOpenapiJsonAnswer struct {
	Components map[string]any    `json:"components"`
	Info       map[string]string `json:"info"`
	Openapi    string            `json:"openapi"`
	Paths      map[string]any    `json:"paths"`
}

// listPeopleAnswer is what GET /api/people answers.
type listPeopleAnswer struct {
	People []map[string]any `json:"people"`
	Total  map[string]any   `json:"total"`
}

// searchPlacesAnswer is what GET /api/places answers.
type searchPlacesAnswer struct {
	Credit string      `json:"credit"`
	Places []placeJSON `json:"places"`
}

// reversePlaceAnswer is what GET /api/places/reverse answers.
type reversePlaceAnswer struct {
	Place *placeJSON `json:"place"`
}

// regulationsAnswer is what GET /api/regulations answers.
type regulationsAnswer struct {
	Regulations []regulationJSON `json:"regulations"`
}

// regulationTemplatesAnswer is what GET /api/regulations/templates answers.
type regulationTemplatesAnswer struct {
	Templates []site.Regulation `json:"templates"`
}

// searchItemsAnswer is what GET /api/search answers.
type searchItemsAnswer struct {
	Hits  []hitJSON      `json:"hits"`
	Next  item.ID        `json:"next"`
	Total map[string]any `json:"total"`
}

// settingsAnswer is what GET /api/settings/calendars answers.
type settingsAnswer struct {
	AllowPrivate   bool   `json:"allowPrivate"`
	External       bool   `json:"external"`
	Google         bool   `json:"google"`
	GoogleRedirect string `json:"googleRedirect"`
}

// deliveryStatusAnswer is what GET /api/settings/delivery answers.
type deliveryStatusAnswer struct {
	DigestMinutes int           `json:"digestMinutes"`
	Status        notify.Status `json:"status"`
}

// faceSettingsAnswer is what GET /api/settings/faces answers.
type faceSettingsAnswer struct {
	Recognition bool `json:"recognition"`
}

// settingsAnswer2 is what GET /api/settings/sign-in answers.
type settingsAnswer2 struct {
	NewAccounts bool `json:"newAccounts"`
	Sso         bool `json:"sso"`
}

// sharesAnswer is what GET /api/shares answers.
type sharesAnswer struct {
	AllowPrivate bool        `json:"allowPrivate"`
	IntervalMax  int         `json:"intervalMax"`
	IntervalMin  int         `json:"intervalMin"`
	Roots        []string    `json:"roots"`
	RootsVar     string      `json:"rootsVar"`
	Shares       []shareJSON `json:"shares"`
}

// listSpacesAnswer is what GET /api/spaces answers.
type listSpacesAnswer struct {
	Spaces []spaceJSON `json:"spaces"`
}

// trashedSpacesAnswer is what GET /api/spaces/trash answers.
type trashedSpacesAnswer struct {
	Spaces []map[string]any `json:"spaces"`
}

// governanceAnswer is what GET /api/spaces/{space}/governance answers.
type governanceAnswer struct {
	Implausible []implausibleJSON `json:"implausible"`
	Personal    []personalJSON    `json:"personal"`
	Reviews     []reviewDueJSON   `json:"reviews"`
	Sensitive   []sensitiveJSON   `json:"sensitive"`
	Stale       []staleJSON       `json:"stale"`
	StaleDays   int               `json:"staleDays"`
}

// noteImportsAnswer is what GET /api/spaces/{space}/imports answers.
type noteImportsAnswer struct {
	Imports []noteimport.Import `json:"imports"`
}

// kanbanBoardAnswer is what GET /api/spaces/{space}/kanbans/{id}/board answers.
type kanbanBoardAnswer struct {
	Columns []columnJSON `json:"columns"`
	Kanban  kanbanJSON   `json:"kanban"`
}

// linkReportAnswer is what GET /api/spaces/{space}/linkcheck answers.
type linkReportAnswer struct {
	Broken    []brokenLinkJSON `json:"broken"`
	By        string           `json:"by"`
	Checked   int              `json:"checked"`
	Enabled   bool             `json:"enabled"`
	Finished  time.Time        `json:"finished"`
	Running   bool             `json:"running"`
	Started   time.Time        `json:"started"`
	Truncated bool             `json:"truncated"`
}

// listGrantsAnswer2 is what GET /api/spaces/{space}/roles answers.
type listGrantsAnswer2 struct {
	Roles []map[string]any `json:"roles"`
}

// starmapAnswer is what GET /api/spaces/{space}/starmap answers.
type starmapAnswer struct {
	Edges     []starEdgeJSON `json:"edges"`
	Nodes     []starNodeJSON `json:"nodes"`
	Truncated bool           `json:"truncated"`
}

// spaceTrashAnswer2 is what GET /api/spaces/{space}/trash answers.
type spaceTrashAnswer2 struct {
	Items []trashEntryJSON `json:"items"`
	Next  item.ID          `json:"next"`
	Total map[string]any   `json:"total"`
}

// treeAnswer is what GET /api/spaces/{space}/tree answers.
type treeAnswer struct {
	Items     []map[string]any `json:"items"`
	Next      item.ID          `json:"next"`
	Total     map[string]any   `json:"total"`
	Truncated bool             `json:"truncated"`
}

// starmapAllAnswer is what GET /api/starmap answers.
type starmapAllAnswer struct {
	Edges     []starEdgeJSON `json:"edges"`
	Grouped   bool           `json:"grouped"`
	Items     int            `json:"items"`
	Nodes     []starNodeJSON `json:"nodes"`
	Truncated bool           `json:"truncated"`
}

// statusAnswer is what GET /api/status answers.
type statusAnswer struct {
	Storage string `json:"storage"`
}

// listSystemRolesAnswer is what GET /api/system-roles answers.
type listSystemRolesAnswer struct {
	Holders []map[string]any `json:"holders"`
}

// listTokensAnswer is what GET /api/tokens answers.
type listTokensAnswer struct {
	Tokens []tokenJSON `json:"tokens"`
}

// listTypesAnswer is what GET /api/types answers.
type listTypesAnswer struct {
	Types []typeJSON `json:"types"`
}

// typeTemplatesAnswer is what GET /api/types/templates answers.
type typeTemplatesAnswer struct {
	Templates []typeJSON `json:"templates"`
}

// listUsersAnswer is what GET /api/users answers.
type listUsersAnswer struct {
	Users []userJSON `json:"users"`
}

// userNamesAnswer is what GET /api/users/names answers.
type userNamesAnswer struct {
	Avatars map[auth.UserID]string `json:"avatars"`
	Deleted []auth.UserID          `json:"deleted"`
	Names   map[auth.UserID]string `json:"names"`
}

// searchUsersAnswer is what GET /api/users/search answers.
type searchUsersAnswer struct {
	Users []userJSON `json:"users"`
}

// liveWhiteboardsAnswer is what GET /api/whiteboards answers.
type liveWhiteboardsAnswer struct {
	Whiteboards []liveWhiteboardJSON `json:"whiteboards"`
}

// listWordTemplatesAnswer is what GET /api/word-templates answers.
type listWordTemplatesAnswer struct {
	ControlPrefix string             `json:"controlPrefix"`
	MaxBytes      int64              `json:"maxBytes"`
	Templates     []wordTemplateJSON `json:"templates"`
}

// checkDuplicatesAnswer is what POST /api/album/duplicates answers.
type checkDuplicatesAnswer struct {
	Matches     [][]duplicateJSON `json:"matches"`
	Pending     int               `json:"pending"`
	SimilarBits int               `json:"similarBits"`
}

// googleSessionAnswer is what POST /api/album/google/sessions answers.
type googleSessionAnswer struct {
	Id           string `json:"id"`
	PickerUri    string `json:"pickerUri"`
	PollInterval int64  `json:"pollInterval"`
	Timeout      int64  `json:"timeout"`
}

// googleImportAnswer is what POST /api/album/google/sessions/{id}/import answers.
type googleImportAnswer struct {
	Attachment attachmentJSON `json:"attachment"`
	Poster     bool           `json:"poster"`
	Skipped    bool           `json:"skipped"`
}

// icloudAlbumAnswer is what POST /api/album/icloud/albums answers.
type icloudAlbumAnswer struct {
	Name   string           `json:"name"`
	Owner  string           `json:"owner"`
	Photos []map[string]any `json:"photos"`
}

// icloudImportAnswer is what POST /api/album/icloud/import answers.
type icloudImportAnswer struct {
	Attachment attachmentJSON `json:"attachment"`
	Poster     bool           `json:"poster"`
	Skipped    bool           `json:"skipped"`
}

// checkBackupDestinationAnswer is what POST /api/backups/check answers.
type checkBackupDestinationAnswer struct {
	Error string `json:"error"`
	Ok    bool   `json:"ok"`
}

// releaseConnectorAnswer is what POST /api/connectors/{id}/release answers.
type releaseConnectorAnswer struct {
	Released []string `json:"released"`
}

// startPublicAnswer is what POST /api/engines/{id}/public-links/{link}/start answers.
type startPublicAnswer struct {
	Started bool `json:"started"`
	Wizard  bool `json:"wizard"`
}

// copyItemAnswer is what POST /api/items/{ref}/copy answers.
type copyItemAnswer struct {
	Copied int            `json:"copied"`
	Item   map[string]any `json:"item"`
}

// claimAnswer is what POST /api/items/{ref}/engine-task/claim answers.
type claimAnswer struct {
	Assignee string `json:"assignee"`
}

// completeAnswer is what POST /api/items/{ref}/engine-task/complete answers.
type completeAnswer struct {
	Completed bool     `json:"completed"`
	Item      itemJSON `json:"item"`
}

// updateFileAnswer is what POST /api/items/{ref}/markdown/update answers.
type updateFileAnswer struct {
	Changed bool     `json:"changed"`
	Item    itemJSON `json:"item"`
}

// readWebLinkAgainAnswer is what POST /api/items/{ref}/weblink answers.
type readWebLinkAgainAnswer struct {
	Changed []string `json:"changed"`
	Item    itemJSON `json:"item"`
	Picture bool     `json:"picture"`
}

// createWhiteboardAnswer is what POST /api/items/{ref}/whiteboards answers.
type createWhiteboardAnswer struct {
	Attachment attachmentJSON `json:"attachment"`
	File       item.ID        `json:"file"`
}

// changeWhiteboardAnswer is what POST /api/items/{ref}/whiteboards/{file}/changes answers.
type changeWhiteboardAnswer struct {
	Elements []string `json:"elements"`
}

// connectCalDAVAnswer is what POST /api/me/calendar-accounts answers.
type connectCalDAVAnswer struct {
	Account   extcal.Account  `json:"account"`
	Calendars []extcal.Remote `json:"calendars"`
}

// createAnswer is what POST /api/me/calendar-views answers.
type createAnswer struct {
	View auth.CalendarView `json:"view"`
}

// newFeedAnswer is what POST /api/me/calendar-views/{id}/feed answers.
type newFeedAnswer struct {
	Secret string            `json:"secret"`
	Url    string            `json:"url"`
	View   auth.CalendarView `json:"view"`
}

// addAnswer is what POST /api/me/calendars answers.
type addAnswer struct {
	Source extcal.Source `json:"source"`
}

// testMessageAnswer is what POST /api/me/contacts/test answers.
type testMessageAnswer struct {
	Results []notify.Result `json:"results"`
}

// createClientAnswer is what POST /api/oauth/clients answers.
type createClientAnswer struct {
	Client clientJSON `json:"client"`
	Secret string     `json:"secret"`
}

// startLinkCheckAnswer is what POST /api/spaces/{space}/linkcheck answers.
type startLinkCheckAnswer struct {
	Links     int  `json:"links"`
	Running   bool `json:"running"`
	Truncated bool `json:"truncated"`
}

// createTokenAnswer is what POST /api/tokens answers.
type createTokenAnswer struct {
	Secret string    `json:"secret"`
	Token  tokenJSON `json:"token"`
}

// handResetAnswer is what POST /api/users/{id}/password-reset answers.
type handResetAnswer struct {
	Expires time.Time `json:"expires"`
	Link    string    `json:"link"`
	Token   string    `json:"token"`
}

// saveWebLinkAnswer is what POST /api/weblinks answers.
type saveWebLinkAnswer struct {
	Item    itemJSON `json:"item"`
	Problem string   `json:"problem"`
}

// addWordTemplateAnswer is what POST /api/word-templates/{id} answers.
type addWordTemplateAnswer struct {
	Template wordTemplateJSON `json:"template"`
	Version  int              `json:"version"`
}

// setPictureFavouriteAnswer is what PUT /api/album/favourites answers.
type setPictureFavouriteAnswer struct {
	Favourite bool    `json:"favourite"`
	First     item.ID `json:"first"`
	Item      item.ID `json:"item"`
}

// setPictureHiddenAnswer is what PUT /api/album/hidden answers.
type setPictureHiddenAnswer struct {
	First  item.ID `json:"first"`
	Hidden bool    `json:"hidden"`
	Item   item.ID `json:"item"`
}

// setFolderHiddenAnswer is what PUT /api/album/folders/hidden answers.
type setFolderHiddenAnswer struct {
	Folder item.ID `json:"folder"`
	Hidden bool    `json:"hidden"`
}

// hiddenFoldersAnswer is what GET /api/album/hidden/folders answers.
type hiddenFoldersAnswer struct {
	Folders []map[string]any `json:"folders"`
}

// setAlbumRetentionAnswer is what PUT /api/album/retention answers.
type setAlbumRetentionAnswer struct {
	Settings site.AlbumRetention `json:"settings"`
}

// setFacesAnswer is what PUT /api/items/{ref}/attachments/{id}/faces answers.
type setFacesAnswer struct {
	Faces     []faceJSON `json:"faces"`
	FacesSeen bool       `json:"facesSeen"`
}

// updateAnswer is what PUT /api/me/calendar-views/{id} answers.
type updateAnswer struct {
	View auth.CalendarView `json:"view"`
}

// updateAnswer2 is what PUT /api/me/calendars/{id} answers.
type updateAnswer2 struct {
	Source extcal.Source `json:"source"`
}

// setRegulationAnswer is what PUT /api/regulations/{id} answers.
type setRegulationAnswer struct {
	Regulations []regulationJSON `json:"regulations"`
}

// setRegulationDocumentAnswer is what PUT /api/regulations/{id}/document answers.
type setRegulationDocumentAnswer struct {
	Regulations []regulationJSON `json:"regulations"`
}

// setSettingsAnswer is what PUT /api/settings/calendars answers.
type setSettingsAnswer struct {
	AllowPrivate   bool   `json:"allowPrivate"`
	External       bool   `json:"external"`
	Google         bool   `json:"google"`
	GoogleRedirect string `json:"googleRedirect"`
}

// setFaceSettingsAnswer is what PUT /api/settings/faces answers.
type setFaceSettingsAnswer struct {
	Forgotten   int  `json:"forgotten"`
	Recognition bool `json:"recognition"`
}

// setPlaceSettingsAnswer is what PUT /api/settings/places answers.
type setPlaceSettingsAnswer struct {
	Active   bool   `json:"active"`
	Geocoder string `json:"geocoder"`
	Search   bool   `json:"search"`
}

// setSettingsAnswer2 is what PUT /api/settings/sign-in answers.
type setSettingsAnswer2 struct {
	NewAccounts bool `json:"newAccounts"`
	Sso         bool `json:"sso"`
}

// renameWordTemplateAnswer is what PUT /api/word-templates/{id} answers.
type renameWordTemplateAnswer struct {
	Template wordTemplateJSON `json:"template"`
}
