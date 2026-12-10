package server

// The requests of routes whose handlers read them into a type of their
// own (ADR-0011, ADR-0282):
// each was a type without a name inside its handler and is named here, so
// that the description can say what the route takes. The handler reads
// into this type, so the two cannot differ.

import (
	"encoding/json"

	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/notes"
	"github.com/dbuchs7/orbithek/internal/whiteboard"
)

// backupRequest is what POST /api/backup takes.
type backupRequest struct {
	Passphrase string `json:"passphrase"`
}

// beginLinkRequest is what POST /api/me/identities/{provider} takes.
type beginLinkRequest struct {
	Password string `json:"password"`
}

// checkBackupDestinationRequest is what POST /api/backups/check takes.
type checkBackupDestinationRequest struct {
	Destination string `json:"destination"`
}

// completeRequest is what POST /api/items/{ref}/engine-task/complete takes.
type completeRequest struct {
	Variables json.RawMessage `json:"variables"`
}

// confirmResetRequest is what POST /api/password-reset/confirm takes.
type confirmResetRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// createTokenRequest is what POST /api/tokens takes.
type createTokenRequest struct {
	Name  string     `json:"name"`
	Scope auth.Scope `json:"scope"`
	Days  int        `json:"days"`
	// Password is the account's password, given again (ADR-0229).
	Password string `json:"password"`
}

// createUserRequest is what POST /api/users takes.
type createUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// loginRequest is what POST /api/login takes.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// requestResetRequest is what POST /api/password-reset takes.
type requestResetRequest struct {
	Username string `json:"username"`
}

// runAutoBackupRequest is what POST /api/backups/run takes.
type runAutoBackupRequest struct {
	Kind string `json:"kind"`
}

// runConnectorRequest is what POST /api/connectors/{id}/run takes.
type runConnectorRequest struct {
	DryRun bool `json:"dryRun"`
	// Full reads the source in full, not only what changed (ADR-0140).
	Full bool `json:"full"`
}

// runShareRequest is what POST /api/shares/{id}/run takes.
type runShareRequest struct {
	DryRun  bool `json:"dryRun"`
	Confirm bool `json:"confirm"`
}

// setDisplayNameRequest is what PUT /api/me/display-name takes.
type setDisplayNameRequest struct {
	DisplayName string `json:"displayName"`
}

// setLanguageRequest is what PUT /api/me/language takes.
type setLanguageRequest struct {
	Language string `json:"language"`
}

// setMyContactsRequest is what PUT /api/me/contacts takes.
type setMyContactsRequest struct {
	auth.Contacts
	// Password is the account's password, given again when the mail
	// address changes (ADR-0229).
	Password string `json:"password"`
}

// setPasswordRequest is what PUT /api/me/password takes.
type setPasswordRequest struct {
	Current string `json:"current"`
	New     string `json:"new"`
}

// setSuspendedRequest is what PUT /api/users/{id}/suspended takes.
type setSuspendedRequest struct {
	Suspended *bool `json:"suspended"`
}

// setUserEmailRequest is what PUT /api/users/{id}/email takes.
type setUserEmailRequest struct {
	Email string `json:"email"`
}

// signupRequest is what POST /api/signup takes.
type signupRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Reason   string `json:"reason"`
}

// startPublicRequest is what POST /api/engines/{id}/public-links/{link}/start takes.
type startPublicRequest struct {
	Variables json.RawMessage `json:"variables"`
	Process   string          `json:"process"`
}

// addNoteRequest is what POST /api/items/{ref}/notes takes.
type addNoteRequest struct {
	Anchor notes.Anchor `json:"anchor"`
	Text   string       `json:"text"`
}

// addRelationRequest is what POST /api/relations takes.
type addRelationRequest struct {
	Type string  `json:"type"`
	From item.ID `json:"from"`
	To   item.ID `json:"to"`
}

// addTransitionRequest is what POST /api/types/{name}/transitions takes.
type addTransitionRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// albumZipRequest is what POST /api/album/zip takes.
type albumZipRequest struct {
	Pictures []struct {
		Item item.ID `json:"item"`
		File item.ID `json:"file"`
	} `json:"pictures"`
}

// appendBlocksRequest is what POST /api/items/{ref}/body/blocks takes.
type appendBlocksRequest struct {
	Blocks []blockJSON `json:"blocks"`
}

// appendDailyNoteRequest is what POST /api/daily/{date}/paragraphs takes.
type appendDailyNoteRequest struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// approveRequest is what POST /api/oauth/approve takes.
type approveRequest struct {
	authRequest
	Deny bool `json:"deny"`
	// Access is what the person allows: full (read and write, the
	// default) or read.
	Access auth.Scope `json:"access"`
}

// changeWhiteboardRequest is what POST /api/items/{ref}/whiteboards/{file}/changes takes.
type changeWhiteboardRequest struct {
	Changes []whiteboard.Change `json:"changes"`
}

// checkDuplicatesRequest is what POST /api/album/duplicates takes.
type checkDuplicatesRequest struct {
	Files []fileCheck `json:"files"`
}

// cleanPictureRequest is what POST /api/items/{ref}/attachments/{id}/retention/clean takes.
type cleanPictureRequest struct {
	Keep *int `json:"keep"`
	Days *int `json:"days"`
}

// commitBodyRequest is what PUT /api/items/{ref}/body takes.
type commitBodyRequest struct {
	Blocks []blockJSON `json:"blocks"`
	// Numbered numbers the headings, or not; absent, the body keeps
	// what it had (ADR-0241).
	Numbered *bool `json:"numbered"`
}

// copyItemRequest is what POST /api/items/{ref}/copy takes.
type copyItemRequest struct {
	Space    string  `json:"space"`
	Parent   item.ID `json:"parent"`
	Title    string  `json:"title"`
	Children bool    `json:"children"`
}

// createAlbumCollectionRequest is what POST /api/album/collections takes.
type createAlbumCollectionRequest struct {
	Space  string  `json:"space"`
	Parent item.ID `json:"parent"`
	Name   string  `json:"name"`
	collectionRuleJSON
}

// createAlbumFolderRequest is what POST /api/album/folders takes.
type createAlbumFolderRequest struct {
	Space  string  `json:"space"`
	Parent item.ID `json:"parent"`
	Name   string  `json:"name"`
}

// createClientRequest is what POST /api/oauth/clients takes.
type createClientRequest struct {
	Name      string   `json:"name"`
	Redirects []string `json:"redirects"`
	Public    bool     `json:"public"`
}

// createKanbanRequest is what POST /api/spaces/{space}/kanbans takes.
type createKanbanRequest struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Label string `json:"label"`
}

// createWhiteboardRequest is what POST /api/items/{ref}/whiteboards takes.
type createWhiteboardRequest struct {
	Title string `json:"title"`
}

// decideSecretRequest is what POST /api/items/{ref}/secrets/{id}/requests/{principal} takes.
type decideSecretRequest struct {
	Grant bool `json:"grant"`
}

// describeLabelRequest is what POST /api/labels/{label}/page takes.
type describeLabelRequest struct {
	Space string `json:"space"`
	Title string `json:"title"`
}

// editNoteRequest is what PUT /api/items/{ref}/notes/{id} takes.
type editNoteRequest struct {
	Text string `json:"text"`
}

// googleImportRequest is what POST /api/album/google/sessions/{id}/import takes.
type googleImportRequest struct {
	Media  string `json:"media"`
	Folder string `json:"folder"`
	// Place keeps where the photo was taken (empty), keeps it to the
	// caller (private, ADR-0178) or removes it (strip, ADR-0177);
	// Strip is the older way of asking to remove it.
	Place string `json:"place"`
	Strip bool   `json:"strip"`
}

// grantRoleRequest is what PUT /api/spaces/{space}/roles/{principal} takes.
type grantRoleRequest struct {
	Role string `json:"role"`
}

// icloudAlbumRequest is what POST /api/album/icloud/albums takes.
type icloudAlbumRequest struct {
	URL string `json:"url"`
}

// icloudImportRequest is what POST /api/album/icloud/import takes.
type icloudImportRequest struct {
	URL    string `json:"url"`
	Photo  string `json:"photo"`
	Folder string `json:"folder"`
	// Place keeps where the photo was taken (empty), keeps it to the
	// caller (private, ADR-0178) or removes it (strip, ADR-0177);
	// Strip is the older way of asking to remove it.
	Place string `json:"place"`
	Strip bool   `json:"strip"`
}

// liveOpsRequest is what POST /api/items/{ref}/live takes.
type liveOpsRequest struct {
	Client string       `json:"client"`
	Ops    []liveOpJSON `json:"ops"`
}

// moveFileRequest is what POST /api/items/{ref}/attachments/{id}/move takes.
type moveFileRequest struct {
	To string `json:"to"`
}

// notificationsSeenRequest is what POST /api/notifications/seen takes.
type notificationsSeenRequest struct {
	Seq int `json:"seq"`
}

// openDailyNoteRequest is what POST /api/daily/{date} takes.
type openDailyNoteRequest struct {
	Title string `json:"title"`
}

// placeCardRequest is what POST /api/spaces/{space}/kanbans/{id}/place takes.
type placeCardRequest struct {
	Card   string  `json:"card"`
	Column item.ID `json:"column"`
	Before string  `json:"before"`
}

// placeItemsRequest is what PUT /api/items/{ref}/order takes.
type placeItemsRequest struct {
	Items  []item.ID `json:"items"`
	Before item.ID   `json:"before"`
}

// placePicturesRequest is what PUT /api/album/order/{ref} takes.
type placePicturesRequest struct {
	Pictures []item.ID `json:"pictures"`
	Before   item.ID   `json:"before"`
}

// previewRequest is what POST /api/linkpreview takes.
type previewRequest struct {
	URL string `json:"url"`
}

// protectRequest is what POST /api/items/{ref}/secrets takes.
type protectRequest struct {
	Block   int      `json:"block"`
	Start   int      `json:"start"`
	End     int      `json:"end"`
	Readers []string `json:"readers"`
	// FromBlock and ToBlock protect whole blocks instead (ADR-0160).
	FromBlock *int `json:"fromBlock"`
	ToBlock   *int `json:"toBlock"`
}

// purgeSpaceRequest is what POST /api/spaces/{space}/purge takes.
type purgeSpaceRequest struct {
	Confirm string `json:"confirm"`
}

// readWebLinkAgainRequest is what POST /api/items/{ref}/weblink takes.
type readWebLinkAgainRequest struct {
	Text bool `json:"text"`
}

// redactRequest is what POST /api/items/{ref}/redact takes.
type redactRequest struct {
	Reason string `json:"reason"`
}

// releaseHoldRequest is what POST /api/items/{ref}/hold/release takes.
type releaseHoldRequest struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason"`
}

// renameKanbanRequest is what PUT /api/spaces/{space}/kanbans/{id} takes.
type renameKanbanRequest struct {
	Name       string             `json:"name"`
	Columns    *[]columnJSON      `json:"columns"`
	CardFields *[]string          `json:"cardFields"`
	ColorField *string            `json:"colorField"`
	Colors     *map[string]string `json:"colors"`
	LaneField  *string            `json:"laneField"`
}

// renamePictureRequest is what PUT /api/items/{ref}/attachments/{id}/name takes.
type renamePictureRequest struct {
	Name string `json:"name"`
}

// renameSpaceRequest is what PUT /api/spaces/{space}/name takes.
type renameSpaceRequest struct {
	Name string `json:"name"`
}

// renameWordTemplateRequest is what PUT /api/word-templates/{id} takes.
type renameWordTemplateRequest struct {
	Name string `json:"name"`
}

// saveWebLinkRequest is what POST /api/weblinks takes.
type saveWebLinkRequest struct {
	URL    string  `json:"url"`
	Space  string  `json:"space"`
	Parent item.ID `json:"parent"`
	Title  string  `json:"title"`
	Quote  string  `json:"quote"`
	Text   bool    `json:"text"`
}

// setAlbumCollectionFolderRequest is what PUT /api/album/collections/{ref}/folder takes.
type setAlbumCollectionFolderRequest struct {
	Folder item.ID `json:"folder"`
}

// setDailyRoomRequest is what PUT /api/daily/room takes.
type setDailyRoomRequest struct {
	Space string `json:"space"`
}

// setFaceSettingsRequest is what PUT /api/settings/faces takes.
type setFaceSettingsRequest struct {
	Recognition bool `json:"recognition"`
}

// setFacesRequest is what PUT /api/items/{ref}/attachments/{id}/faces takes.
type setFacesRequest struct {
	Faces []faceJSON `json:"faces"`
}

// setGeotagRequest is what PUT /api/items/{ref}/attachments/{id}/geotag takes.
type setGeotagRequest struct {
	Lat  *float64 `json:"lat"`
	Lon  *float64 `json:"lon"`
	Name string   `json:"name"`
}

// setItemTemplateRequest is what POST /api/items/{ref}/template takes.
type setItemTemplateRequest struct {
	Version int `json:"version"`
}

// setPictureFavouriteRequest is what PUT /api/album/favourites takes.
type setPictureFavouriteRequest struct {
	Item      item.ID `json:"item"`
	File      item.ID `json:"file"`
	Favourite bool    `json:"favourite"`
}

// setPictureHiddenRequest is what PUT /api/album/hidden takes.
type setPictureHiddenRequest struct {
	Item   item.ID `json:"item"`
	File   item.ID `json:"file"`
	Hidden bool    `json:"hidden"`
}

// setFolderHiddenRequest is what PUT /api/album/folders/hidden takes.
type setFolderHiddenRequest struct {
	Folder item.ID `json:"folder"`
	Hidden bool    `json:"hidden"`
}

// setPictureLabelsRequest is what PUT /api/items/{ref}/attachments/{id}/labels takes.
type setPictureLabelsRequest struct {
	Labels []string `json:"labels"`
}

// setPictureNotesRequest is what PUT /api/items/{ref}/attachments/{id}/notes takes.
type setPictureNotesRequest struct {
	Notes string `json:"notes"`
}

// setPictureRetentionRequest is what PUT /api/items/{ref}/attachments/{id}/retention takes.
type setPictureRetentionRequest struct {
	Keep    int  `json:"keep"`
	Days    int  `json:"days"`
	Default bool `json:"default"`
}

// setPlacePrivateRequest is what PUT /api/items/{ref}/attachments/{id}/place takes.
type setPlacePrivateRequest struct {
	Private bool `json:"private"`
}

// setPlaceSettingsRequest is what PUT /api/settings/places takes.
type setPlaceSettingsRequest struct {
	Search bool `json:"search"`
}

// setSecretReadersRequest is what PUT /api/items/{ref}/secrets/{id} takes.
type setSecretReadersRequest struct {
	Readers []string `json:"readers"`
}

// setTakenRequest is what PUT /api/items/{ref}/attachments/{id}/taken takes.
type setTakenRequest struct {
	Taken  string `json:"taken"`
	Offset string `json:"offset"`
}

// turnPictureRequest is what POST /api/items/{ref}/attachments/{id}/turn takes.
type turnPictureRequest struct {
	By int `json:"by"`
}

// whiteboardOpsRequest is what POST /api/items/{ref}/whiteboards/{file}/live takes.
type whiteboardOpsRequest struct {
	Client string          `json:"client"`
	Ops    []whiteboard.Op `json:"ops"`
}
