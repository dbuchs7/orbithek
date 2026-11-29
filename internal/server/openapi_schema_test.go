package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestTheDescriptionDerivesSchemasFromTheHandlersTypes (ADR-0011): a route
// that names the types of its request and response has their schemas in
// the description, read from those types; every reference resolves; a
// route that names none says nothing about its body.
func TestTheDescriptionDerivesSchemasFromTheHandlersTypes(t *testing.T) {
	w := newWorld(t)
	doc := w.vera.expect("GET", "/api/openapi.json", "", http.StatusOK)
	defs := field(doc, "components", "schemas").(map[string]any)

	title := field(doc, "paths", "/api/items/{ref}/title", "put").(map[string]any)
	req := field(title, "requestBody", "content", "application/json", "schema").(map[string]any)
	if req["$ref"] != "#/components/schemas/titleRequest" {
		t.Fatalf("the title's request = %v", req)
	}
	if got := field(defs, "titleRequest", "properties", "title", "type"); got != "string" {
		t.Errorf("titleRequest.title is %v", got)
	}
	if got := field(title, "responses", "2XX", "content", "application/json", "schema", "$ref"); got != "#/components/schemas/itemAnswer" {
		t.Errorf("the title's answer = %v", got)
	}
	if got := field(defs, "itemAnswer", "properties", "item", "$ref"); got != "#/components/schemas/itemJSON" {
		t.Errorf("itemAnswer.item = %v", got)
	}
	it := field(defs, "itemJSON", "properties").(map[string]any)
	for name, want := range map[string]string{"id": "string", "version": "integer", "labels": "array", "properties": "object", "body": "array"} {
		if got := it[name].(map[string]any)["type"]; got != want {
			t.Errorf("itemJSON.%s is %v, want %s", name, got, want)
		}
	}
	if got := field(it, "body", "items", "$ref"); got != "#/components/schemas/blockJSON" {
		t.Errorf("a body's blocks = %v", got)
	}
	if got := field(it, "stateSince"); got.(map[string]any)["format"] != "date-time" {
		t.Errorf("a point in time = %v", got)
	}
	// A value of any shape is described as any JSON value.
	if got := field(defs, "propertyRequest", "properties", "value").(map[string]any); len(got) != 0 {
		t.Errorf("a property's value = %v", got)
	}

	// Every reference in the document names a schema that is there.
	raw, _ := json.Marshal(doc)
	for _, part := range strings.Split(string(raw), `"$ref":"#/components/schemas/`)[1:] {
		name, _, _ := strings.Cut(part, `"`)
		if _, ok := defs[name]; !ok {
			t.Errorf("the description refers to %s, which it does not describe", name)
		}
	}

	// A route that names no types — it answers a picture, not JSON — says
	// nothing of its body.
	get := field(doc, "paths", "/api/spaces/{space}/icon", "get").(map[string]any)
	if get["requestBody"] != nil || get["responses"] != nil {
		t.Errorf("a route without types describes %v", get)
	}
}

// TestSchemasOfGoTypes covers what the derivation reads from a type.
func TestSchemasOfGoTypes(t *testing.T) {
	type inner struct {
		N int `json:"n"`
	}
	type embedded struct {
		Flat string `json:"flat"`
	}
	type outer struct {
		embedded
		Name    string            `json:"name"`
		Skip    string            `json:"-"`
		Plain   float64           // without a tag, its Go name
		When    *time.Time        `json:"when,omitempty"`
		Bytes   []byte            `json:"bytes"`
		Many    []inner           `json:"many"`
		By      map[string]inner  `json:"by"`
		Any     any               `json:"any"`
		Self    *outer            `json:"self"`
		Inline  struct{ B bool }  `json:"inline"`
		Counted map[string]uint16 `json:"counted"`
	}
	s := &schemas{defs: map[string]any{}}
	if got := s.of(outer{}); got["$ref"] != "#/components/schemas/outer" {
		t.Fatalf("a named struct = %v", got)
	}
	props := s.defs["outer"].(map[string]any)["properties"].(map[string]any)
	want := map[string]string{
		"flat": `{"type":"string"}`, "name": `{"type":"string"}`, "Plain": `{"type":"number"}`,
		"when":    `{"format":"date-time","type":"string"}`,
		"bytes":   `{"contentEncoding":"base64","type":"string"}`,
		"many":    `{"items":{"$ref":"#/components/schemas/inner"},"type":"array"}`,
		"by":      `{"additionalProperties":{"$ref":"#/components/schemas/inner"},"type":"object"}`,
		"any":     `{}`,
		"self":    `{"$ref":"#/components/schemas/outer"}`,
		"inline":  `{"properties":{"B":{"type":"boolean"}},"type":"object"}`,
		"counted": `{"additionalProperties":{"type":"integer"},"type":"object"}`,
	}
	for name, w := range want {
		got, _ := json.Marshal(props[name])
		if string(got) != w {
			t.Errorf("%s = %s, want %s", name, got, w)
		}
	}
	if len(props) != len(want) {
		t.Errorf("members %v: a skipped member is described", props)
	}
	if got, _ := json.Marshal(s.of(nil)); string(got) != `{}` {
		t.Errorf("nothing = %s", got)
	}
}
