package item

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// A request for a room waits for an administrator; approving it creates
// the room and makes the requester its administrator in one batch
// (ADR-0286).
func TestApprovingARequestCreatesTheRoomWithTheRequesterAsItsAdministrator(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	rq, err := anna.RequestSpace("DOCS", "  Documentation ", "Handbooks of the team")
	noErr(t, err)
	if rq.State != RequestWaiting || rq.Requester != "anna" || rq.Key != "DOCS" || rq.Name != "Documentation" || rq.Purpose != "Handbooks of the team" {
		t.Fatalf("request = %+v", rq)
	}
	if s.HasSpace("DOCS") {
		t.Fatal("asking created the room")
	}
	if got := s.WaitingSpaceRequests(); len(got) != 1 || got[0].ID != rq.ID {
		t.Fatalf("waiting = %+v", got)
	}
	before := len(s.Log())
	got, err := s.ApproveSpaceRequest("admin", rq.ID, "", "", SpaceAdmin)
	noErr(t, err)
	if got.State != RequestApproved || got.Space != "DOCS" || got.SpaceName != "Documentation" || got.Role != SpaceAdmin || got.DecidedBy != "admin" {
		t.Fatalf("approved = %+v", got)
	}
	log := s.Log()[before:]
	if len(log) != 3 || log[0].Kind != SpaceRequestApproved || log[1].Kind != SpaceCreated || log[2].Kind != RoleGranted || log[0].Batch == 0 || log[0].Batch != log[2].Batch {
		t.Fatalf("approval batch = %+v", log)
	}
	if !s.HasSpace("DOCS") || s.GrantedRole("DOCS", "anna") != SpaceAdmin {
		t.Fatalf("room or role missing: space=%v role=%v", s.HasSpace("DOCS"), s.GrantedRole("DOCS", "anna"))
	}
	if len(s.WaitingSpaceRequests()) != 0 {
		t.Fatal("an approved request still waits")
	}
	// The requester works in the room at once.
	mustItem(t)(anna.Create(NewItem{Space: "DOCS", Type: "page", Title: "Start"}))
}

func TestAnAdministratorChoosesTheKeyNameAndRoleAtApproval(t *testing.T) {
	s := setup(t)
	rq, err := s.As("ben").RequestSpace("PLAT", "Platform", "A second platform room")
	noErr(t, err)
	// The proposed key is taken: the batch is refused and the request
	// keeps waiting.
	if _, err := s.ApproveSpaceRequest("admin", rq.ID, "", "", SpaceAdmin); !errors.Is(err, ErrValidation) {
		t.Fatalf("approving with a taken key: %v", err)
	}
	if got, _ := s.SpaceRequest(rq.ID); got.State != RequestWaiting {
		t.Fatalf("after a refused approval the request is %s", got.State)
	}
	got, err := s.ApproveSpaceRequest("admin", rq.ID, "PLAT2", "Platform two", Editor)
	noErr(t, err)
	if got.Space != "PLAT2" || got.SpaceName != "Platform two" || got.Key != "PLAT" || s.GrantedRole("PLAT2", "ben") != Editor {
		t.Fatalf("approved = %+v, role %v", got, s.GrantedRole("PLAT2", "ben"))
	}
	if _, err := s.ApproveSpaceRequest("admin", rq.ID, "PLAT3", "", SpaceAdmin); !errors.Is(err, ErrValidation) {
		t.Fatalf("approving twice: %v", err)
	}
}

func TestARejectedRequestKeepsItsReasonForTheRequester(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	rq, err := anna.RequestSpace("TMP", "Temporary", "For a week")
	noErr(t, err)
	if _, err := s.RejectSpaceRequest("admin", rq.ID, strings.Repeat("x", MaxSpaceRequestText+1)); !errors.Is(err, ErrValidation) {
		t.Fatalf("a long reason: %v", err)
	}
	_, err = s.RejectSpaceRequest("admin", rq.ID, " Use the room OPS ")
	noErr(t, err)
	own := anna.SpaceRequests()
	if len(own) != 1 || own[0].State != RequestRejected || own[0].Reason != "Use the room OPS" || s.HasSpace("TMP") {
		t.Fatalf("own = %+v", own)
	}
	if _, err := s.RejectSpaceRequest("admin", rq.ID, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("rejecting twice: %v", err)
	}
}

func TestOnlyTheRequesterWithdrawsAWaitingRequest(t *testing.T) {
	s := setup(t)
	rq, err := s.As("anna").RequestSpace("DOCS", "Documentation", "Handbooks")
	noErr(t, err)
	// Another's request does not exist for ben (D10).
	if err := s.As("ben").WithdrawSpaceRequest(rq.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("withdrawing another's request: %v", err)
	}
	if got := s.As("ben").SpaceRequests(); len(got) != 0 {
		t.Fatalf("ben sees %+v", got)
	}
	noErr(t, s.As("anna").WithdrawSpaceRequest(rq.ID))
	if got, _ := s.SpaceRequest(rq.ID); got.State != RequestWithdrawn || got.DecidedBy != "anna" {
		t.Fatalf("withdrawn = %+v", got)
	}
	if err := s.As("anna").WithdrawSpaceRequest(rq.ID); !errors.Is(err, ErrValidation) {
		t.Fatalf("withdrawing twice: %v", err)
	}
	if _, err := s.ApproveSpaceRequest("admin", rq.ID, "", "", SpaceAdmin); !errors.Is(err, ErrValidation) {
		t.Fatalf("approving a withdrawn request: %v", err)
	}
}

// The key is checked for its form only: a refusal for a taken key would
// tell the requester of a room they cannot see (D10).
func TestARequestDoesNotTellWhetherAKeyIsTaken(t *testing.T) {
	s := setup(t)
	if _, err := s.As("anna").RequestSpace("OPS", "Operations", "Ours"); err != nil {
		t.Fatalf("a taken key was refused: %v", err)
	}
	cases := map[string][3]string{
		"lower-case key": {"docs", "Documentation", "Handbooks"},
		"no name":        {"DOCS", "  ", "Handbooks"},
		"two lines":      {"DOCS", "Docu\nmentation", "Handbooks"},
		"long name":      {"DOCS", strings.Repeat("n", maxSpaceName+1), "Handbooks"},
		"no purpose":     {"DOCS", "Documentation", " "},
		"long purpose":   {"DOCS", "Documentation", strings.Repeat("p", MaxSpaceRequestText+1)},
	}
	for name, c := range cases {
		if _, err := s.As("anna").RequestSpace(c[0], c[1], c[2]); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWaitingRequestsAreBoundedPerAccountAndInAll(t *testing.T) {
	small := budget.Default()
	small.SpaceRequestsPerAccount, small.SpaceRequests = 2, 3
	budget.Set(small)
	t.Cleanup(func() { budget.Set(budget.Default()) })
	s := setup(t)
	anna := s.As("anna")
	first, err := anna.RequestSpace("A", "A", "a")
	noErr(t, err)
	_, err = anna.RequestSpace("B", "B", "b")
	noErr(t, err)
	if _, err := anna.RequestSpace("C", "C", "c"); !errors.Is(err, ErrTooManyWaiting) {
		t.Fatalf("a third of anna's: %v", err)
	}
	_, err = s.As("ben").RequestSpace("D", "D", "d")
	noErr(t, err)
	if _, err := s.As("carl").RequestSpace("E", "E", "e"); !errors.Is(err, ErrRequestsFull) {
		t.Fatalf("a fourth in all: %v", err)
	}
	// A decided request no longer counts.
	noErr(t, anna.WithdrawSpaceRequest(first.ID))
	if _, err := anna.RequestSpace("C", "C", "c"); err != nil {
		t.Fatalf("after withdrawing one: %v", err)
	}
}

// Deleting an account withdraws its waiting requests in the batch that
// takes back its roles.
func TestRevokingEverythingWithdrawsTheWaitingRequests(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	waiting, err := anna.RequestSpace("DOCS", "Documentation", "Handbooks")
	noErr(t, err)
	done, err := anna.RequestSpace("TMP", "Temporary", "A week")
	noErr(t, err)
	_, err = s.RejectSpaceRequest("admin", done.ID, "")
	noErr(t, err)
	noErr(t, s.RevokeAll("admin", "anna"))
	if got, _ := s.SpaceRequest(waiting.ID); got.State != RequestWithdrawn {
		t.Fatalf("waiting request after revoking = %s", got.State)
	}
	if got, _ := s.SpaceRequest(done.ID); got.State != RequestRejected {
		t.Fatalf("decided request after revoking = %s", got.State)
	}
}

// Requests are system objects: they appear in nobody's change feed, and
// replaying the log rebuilds them as they were.
func TestRequestsStayOutOfTheChangeFeedAndSurviveReplay(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	start := s.Seq()
	rq, err := anna.RequestSpace("DOCS", "Documentation", "Handbooks")
	noErr(t, err)
	_, err = anna.RequestSpace("TMP", "Temporary", "A week")
	noErr(t, err)
	_, err = s.ApproveSpaceRequest("admin", rq.ID, "", "Docs", SpaceAdmin)
	noErr(t, err)
	for _, who := range []string{"anna", "ben"} {
		got, _ := s.As(who).Changes(start, 100)
		for _, c := range got {
			if e := s.Log()[c.Seq-1]; e.Kind == SpaceRequested || e.Kind == SpaceRequestApproved {
				t.Errorf("%s's feed holds %s", who, e.Kind)
			}
		}
	}
	re, err := Replay(s.Log())
	noErr(t, err)
	if got, want := re.AllSpaceRequests(), s.AllSpaceRequests(); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("replayed requests = %+v, want %+v", got, want)
	}
}

// The requester hears of the decision in their notifications, without
// watching anything; nobody else does, and withdrawing is not told
// (ADR-0289).
func TestTheRequesterIsToldOfTheDecision(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	docs, err := anna.RequestSpace("DOCS", "Documentation", "Handbooks")
	noErr(t, err)
	tmp, err := anna.RequestSpace("TMP", "Temporary", "A week")
	noErr(t, err)
	old, err := anna.RequestSpace("OLD", "Old", "Not needed")
	noErr(t, err)
	seen := s.Seq()
	_, err = s.ApproveSpaceRequest("admin", docs.ID, "DOCS2", "Docs", SpaceAdmin)
	noErr(t, err)
	_, err = s.RejectSpaceRequest("admin", tmp.ID, "Use OPS")
	noErr(t, err)
	noErr(t, anna.WithdrawSpaceRequest(old.ID))

	got, more := anna.Notifications(0, 10)
	if more || len(got) != 2 {
		t.Fatalf("anna's notifications = %+v", got)
	}
	rejected, approved := got[0], got[1]
	if rejected.Kind != SpaceRequestRejected || rejected.Space != "TMP" || rejected.Title != "Temporary" || rejected.Actor != "" || rejected.Item != "" {
		t.Errorf("rejected = %+v", rejected)
	}
	if approved.Kind != SpaceRequestApproved || approved.Space != "DOCS2" || approved.Title != "Docs" || approved.Actor != "" {
		t.Errorf("approved = %+v", approved)
	}
	if n := anna.Unread(seen, 10); n != 2 {
		t.Errorf("unread = %d", n)
	}
	for _, who := range []string{"admin", "ben"} {
		if list, _ := s.As(who).Notifications(0, 10); len(list) != 0 {
			t.Errorf("%s is told %+v", who, list)
		}
	}
}

// A new request tells the installation's administrators, naming the
// requester; nobody else, and not the requester
// (ADR-draft-administrators-hear-of-a-new-request).
func TestAdministratorsAreToldOfANewRequest(t *testing.T) {
	s := setup(t)
	noErr(t, s.GrantSystemRole("admin", "boss", RoleAdmin))
	noErr(t, s.GrantSystemRole("admin", "carl", RoleAdmin))
	seen := s.Seq()
	_, err := s.As("anna").RequestSpace("DOCS", "Documentation", "Handbooks")
	noErr(t, err)
	// An administrator's own request does not tell them, but the others.
	_, err = s.As("carl").RequestSpace("OWN", "Own", "Mine")
	noErr(t, err)

	got, _ := s.As("boss").Notifications(0, 10)
	if len(got) != 2 || got[1].Kind != SpaceRequested || got[1].Actor != "anna" || got[1].Space != "DOCS" || got[1].Title != "Documentation" || got[1].Item != "" {
		t.Fatalf("boss's notifications = %+v", got)
	}
	if n := s.As("boss").Unread(seen, 10); n != 2 {
		t.Errorf("boss's unread = %d", n)
	}
	if got, _ := s.As("carl").Notifications(0, 10); len(got) != 1 || got[0].Actor != "anna" {
		t.Errorf("carl's notifications = %+v", got)
	}
	for _, who := range []string{"anna", "ben"} {
		if got, _ := s.As(who).Notifications(0, 10); len(got) != 0 {
			t.Errorf("%s is told %+v", who, got)
		}
	}
	// One who became an account after the request is not told of it.
	if got, _ := s.As("boss").Since(s.Log()[len(s.Log())-1].At.Add(time.Second)).Notifications(0, 10); len(got) != 0 {
		t.Errorf("a later account is told %+v", got)
	}
}
