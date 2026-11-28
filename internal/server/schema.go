package server

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

// schemas derives JSON Schemas (OpenAPI 3.1) from the Go types the
// handlers decode and answer with, so that the description says what the
// code does and cannot drift from it (ADR-0011). A named struct becomes a
// schema under components, referred to by its name.
//
// A schema names the members and their types. It does not say which
// members are required: a request's missing member is read as its zero
// value, and what a route then refuses is its handler's rule, which the
// type does not show.
type schemas struct {
	defs map[string]any
}

var (
	schemaTime      = reflect.TypeFor[time.Time]()
	schemaRaw       = reflect.TypeFor[json.RawMessage]()
	schemaMarshaler = reflect.TypeFor[json.Marshaler]()
)

// of is the schema of a value's type.
func (s *schemas) of(v any) map[string]any { return s.typ(reflect.TypeOf(v)) }

func (s *schemas) typ(t reflect.Type) map[string]any {
	if t == nil {
		return map[string]any{}
	}
	switch {
	case t == schemaTime:
		return map[string]any{"type": "string", "format": "date-time"}
	case t == schemaRaw:
		return map[string]any{} // any JSON value
	case t.Kind() != reflect.Pointer && (t.Implements(schemaMarshaler) || reflect.PointerTo(t).Implements(schemaMarshaler)):
		return map[string]any{} // written by its own method; its shape is not read from the type
	}
	switch t.Kind() {
	case reflect.Pointer:
		return s.typ(t.Elem())
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "contentEncoding": "base64"}
		}
		return map[string]any{"type": "array", "items": s.typ(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": s.typ(t.Elem())}
	case reflect.Struct:
		if t.Name() == "" {
			return s.object(t)
		}
		name := t.Name()
		if _, known := s.defs[name]; !known {
			s.defs[name] = map[string]any{} // held while its members are read: a type may hold itself
			s.defs[name] = s.object(t)
		}
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	return map[string]any{} // an interface: any JSON value
}

// object is the schema of a struct: its exported members by their JSON
// names, an embedded struct's members among them.
func (s *schemas) object(t reflect.Type) map[string]any {
	props := map[string]any{}
	s.members(t, props)
	return map[string]any{"type": "object", "properties": props}
}

func (s *schemas) members(t reflect.Type, props map[string]any) {
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			if e := f.Type; e.Kind() == reflect.Struct || (e.Kind() == reflect.Pointer && e.Elem().Kind() == reflect.Struct) {
				if e.Kind() == reflect.Pointer {
					e = e.Elem()
				}
				s.members(e, props)
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		props[name] = s.typ(f.Type)
	}
}
