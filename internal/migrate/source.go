// Package migrate imports content from Jira and Confluence into items
// (ADR-0023). Readers for each source API or export format produce a
// Snapshot, the canonical source model; Derive proposes a Mapping from it;
// Run writes the result through the validated store commands, in two passes,
// idempotently, optionally as a dry run or as a one-way sync.
//
// The readers for Atlassian Cloud (ConfluenceCloud, JiraCloud) produce a
// Snapshot through the REST APIs; readers for other sources plug into the
// same seam.
package migrate

import "time"

// Snapshot is the canonical source model of one Atlassian site.
type Snapshot struct {
	// Instance identifies the site, e.g. its host name. Together with the
	// system ("jira", "confluence") and an object's ID it forms the origin.
	Instance string

	Users []SrcUser

	// Jira
	Projects   []SrcSpace
	IssueTypes []SrcIssueType
	Issues     []SrcIssue

	// Confluence
	Spaces []SrcSpace
	Pages  []SrcPage
}

// SrcUser is a source account.
type SrcUser struct {
	ID    string
	Name  string
	Email string
}

// SrcSpace is a Jira project or a Confluence space.
type SrcSpace struct {
	Key  string
	Name string
}

// SrcIssueType is a Jira issue type with its fields and workflow.
type SrcIssueType struct {
	Name     string
	Fields   []SrcField
	Workflow SrcWorkflow
}

// SrcField is a Jira field. Kind is one of "string", "number", "date",
// "user", "option"; anything else cannot be mapped and is reported.
type SrcField struct {
	ID      string
	Name    string
	Kind    string
	Options []string
}

// SrcWorkflow is a Jira workflow.
type SrcWorkflow struct {
	Initial     string
	Statuses    []string
	Transitions []SrcTransition
}

// SrcTransition is a Jira workflow transition.
type SrcTransition struct {
	Name string
	From []string
	To   string
}

// SrcIssue is a Jira issue. Parent is the external ID of the parent issue
// (sub-tasks). Description is plain text; readers convert Jira's rich
// formats before. Raw is the original representation, kept on the item.
type SrcIssue struct {
	ID          string
	Key         string
	Project     string
	Type        string
	Summary     string
	Status      string
	Parent      string
	Description string
	Fields      map[string]any
	Links       []SrcLink
	Version     string
	Raw         string
	// What people said and attached, and what changed over time
	// (ADR-draft-an-import-brings-comments-files-and-history).
	Comments    []SrcComment
	Attachments []SrcAttachment
	History     []SrcChange
}

// SrcLink is a Jira issue link to another issue, by external ID.
type SrcLink struct {
	Type   string
	Target string
}

// SrcPage is a Confluence page. Body is in storage format. The allow lists
// are page restrictions, as source account IDs.
type SrcPage struct {
	ID            string
	Space         string
	Title         string
	Parent        string
	Body          string
	ReadAllowList []string
	EditAllowList []string
	Version       string
	Raw           string
	// Footer comments, attached files and the page's versions
	// (ADR-draft-an-import-brings-comments-files-and-history).
	Comments    []SrcComment
	Attachments []SrcAttachment
	History     []SrcChange
}

// SrcComment is a comment on an issue or a page. Body is plain text;
// Author a source account, AuthorName its name where the source tells it.
type SrcComment struct {
	ID         string
	Author     string
	AuthorName string
	Created    time.Time
	Body       string
}

// SrcAttachment is a file attached to an issue or a page: what the source
// says of it, and where its content is read. The content is fetched when
// the files are stored (StoreFiles), not with the snapshot.
type SrcAttachment struct {
	ID   string
	Name string
	Size int64
	// URL is the address of the content: absolute on the source site, or
	// a path of it.
	URL string
}

// SrcChange is one entry of the source's history: a field of an issue
// that changed, or a version of a page. What is the change in words.
type SrcChange struct {
	At         time.Time
	Author     string
	AuthorName string
	What       string
}
