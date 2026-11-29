package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// A route's Request and Response types are what the description is made
// from (ADR-0011). A description is worth what it promises: so every
// request a test makes of a described route is held against those types.
// An answer with a field the Response type does not know, or a request the
// server took that the Request type does not hold, fails the test that
// made it (ADR-draft-the-description-is-held-against-the-answers).

// fitting wraps the handler of the routes so that every exchange is
// checked against the types its route names.
func fitting(t *testing.T, routes []Route, h http.Handler) http.Handler {
	mux := http.NewServeMux()
	byPattern := map[string]Route{}
	for _, r := range routes {
		if r.Request == nil && r.Response == nil {
			continue
		}
		p := r.Method + " " + r.Pattern
		byPattern[p] = r
		mux.Handle(p, http.NotFoundHandler())
	}
	all := http.NewServeMux()
	for _, r := range routes {
		all.Handle(r.Method+" "+r.Pattern, http.NotFoundHandler())
	}
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, pattern := mux.Handler(req)
		route, described := byPattern[pattern]
		if !described {
			// A route that names no types must exchange no JSON: what a
			// test sees it take or answer would be missing from the
			// description.
			_, p := all.Handler(req)
			var sent []byte
			if req.Body != nil && strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
				sent, _ = io.ReadAll(req.Body)
				req.Body = io.NopCloser(bytes.NewReader(sent))
			}
			rec := &answerCopy{ResponseWriter: w, status: http.StatusOK}
			h.ServeHTTP(rec, req)
			if rec.status < 200 || rec.status > 299 || p == "" || notDescribedYet[p] != "" {
				return
			}
			if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt == "application/json" && rec.body.Len() > 0 {
				t.Errorf("%s answers JSON and names no Response type", p)
			}
			if len(bytes.TrimSpace(sent)) > 0 {
				t.Errorf("%s takes JSON and names no Request type", p)
			}
			return
		}
		var sent []byte
		if route.Request != nil && req.Body != nil {
			sent, _ = io.ReadAll(req.Body)
			req.Body = io.NopCloser(bytes.NewReader(sent))
		}
		rec := &answerCopy{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, req)
		if rec.status < 200 || rec.status > 299 {
			return // a refusal is described by its status alone
		}
		if route.Request != nil && len(bytes.TrimSpace(sent)) > 0 {
			if err := fits(sent, route.Request); err != nil {
				t.Errorf("%s: the server took a request that %T does not describe: %v\n%s", pattern, route.Request, err, sent)
			}
		}
		mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type"))
		if route.Response != nil && mt == "application/json" && rec.body.Len() > 0 {
			if err := fits(rec.body.Bytes(), route.Response); err != nil {
				t.Errorf("%s: the answer does not fit %T: %v\n%.600s", pattern, route.Response, err, rec.body.Bytes())
			}
		}
	})
}

// notDescribedYet are the routes that exchange JSON and name no types
// yet, each with the reason. A route is taken off the list when it is
// described; none is added without a reason.
var notDescribedYet = map[string]string{
	// A protocol of its own, described by its specification: JSON-RPC as
	// the Model Context Protocol uses it; the tools say their own schemas.
	"POST /mcp": "the Model Context Protocol: JSON-RPC, described by the protocol and by each tool's own schema (ADR-0012)",
	// OAuth, as its RFCs describe it.
	"GET /.well-known/oauth-authorization-server":   "authorization server metadata, as RFC 8414 describes it",
	"GET /.well-known/oauth-protected-resource":     "protected resource metadata, as RFC 9728 describes it",
	"GET /.well-known/oauth-protected-resource/mcp": "protected resource metadata, as RFC 9728 describes it",
	"POST /oauth/token":                             "the token endpoint, as RFC 6749 describes it",
	"POST /oauth/register":                          "dynamic client registration, as RFC 7591 describes it",
	// The shop hands the engine's answers on as they are (ADR-0251): their
	// shape is the engine's, described by the engine.
	"GET /api/engines/{id}/shop/catalogs":                                                 "the engine's answer, handed on as it is",
	"GET /api/engines/{id}/shop/forms/{form}":                                             "the engine's answer, handed on as it is",
	"POST /api/engines/{id}/shop/releases/{release}/items/{item}/form-data/{field}/query": "the engine's request and answer, handed on as they are",
	"POST /api/engines/{id}/shop/orders":                                                  "the engine's request and answer, handed on as they are",
	"GET /api/engines/{id}/shop/orders":                                                   "the engine's answer, handed on as it is",
	"GET /api/engines/{id}/shop/orders/{order}":                                           "the engine's answer, handed on as it is",
	"POST /api/engines/{id}/shop/orders/{order}/cancel":                                   "the engine's request and answer, handed on as they are",
	"POST /api/engines/{id}/shop/orders/{order}/lines/{item}/cancel":                      "the engine's request and answer, handed on as they are",
	"POST /api/engines/{id}/shop/orders/{order}/lines/{item}/return":                      "the engine's request and answer, handed on as they are",
	"GET /api/engines/{id}/shop/approvals":                                                "the engine's answer, handed on as it is",
	"POST /api/engines/{id}/shop/approvals/decide":                                        "the engine's request and answer, handed on as they are",
	"GET /api/engines/{id}/shop/tasks":                                                    "the engine's answer, handed on as it is",
}

// fits reports why a JSON text is not a value of the type of want: a
// field the type does not know, or a value of another kind.
func fits(data []byte, want any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(reflect.New(reflect.TypeOf(want)).Interface())
}

// answerCopy keeps what a handler answers while it is sent on.
type answerCopy struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (a *answerCopy) WriteHeader(code int) {
	a.status = code
	a.ResponseWriter.WriteHeader(code)
}

func (a *answerCopy) Write(p []byte) (int, error) {
	a.body.Write(p)
	return a.ResponseWriter.Write(p)
}

func (a *answerCopy) Flush() {
	if f, ok := a.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (a *answerCopy) Unwrap() http.ResponseWriter { return a.ResponseWriter }

// TestFitsFindsWhatATypeDoesNotDescribe: the check itself.
func TestFitsFindsWhatATypeDoesNotDescribe(t *testing.T) {
	type answer struct {
		Name  string `json:"name"`
		Count int    `json:"count,omitempty"`
	}
	if err := fits([]byte(`{"name":"a","count":2}`), answer{}); err != nil {
		t.Errorf("a fitting answer: %v", err)
	}
	if err := fits([]byte(`{"name":"a","extra":true}`), answer{}); err == nil || !strings.Contains(err.Error(), "extra") {
		t.Errorf("an unknown field: %v", err)
	}
	if err := fits([]byte(`{"name":7}`), answer{}); err == nil {
		t.Error("a value of another kind fits")
	}
}

// TestTheExceptionsNameRoutes: a route taken off the server leaves the
// list of exceptions too.
func TestTheExceptionsNameRoutes(t *testing.T) {
	_, d := setupAuth(t)
	served := map[string]bool{}
	for _, r := range Routes(d) {
		served[r.Method+" "+r.Pattern] = true
	}
	// Served only where an operator turns it on.
	served["POST /oauth/register"] = true
	for p, reason := range notDescribedYet {
		if !served[p] {
			t.Errorf("%s is no route any more", p)
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s is excepted without a reason", p)
		}
	}
}
