package main

import (
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/otuschhoff/tblx/guimodel"
)

func TestSetPayloadVersion(t *testing.T) {
	for _, test := range []struct {
		name       string
		properties map[string]*jsonschema.Schema
		wantError  bool
	}{
		{name: "missing property", wantError: true},
		{name: "nil property", properties: map[string]*jsonschema.Schema{"version": nil}, wantError: true},
		{name: "version property", properties: map[string]*jsonschema.Schema{"version": {Type: "integer"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			schema := &jsonschema.Schema{Properties: test.properties}
			err := setPayloadVersion(schema)
			if test.wantError {
				if err == nil || !strings.Contains(err.Error(), `"version" property`) {
					t.Fatalf("expected a descriptive version property error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if version := schema.Properties["version"].Const; version == nil || *version != guimodel.Version {
				t.Errorf("schema version const = %v, want %d", version, guimodel.Version)
			}
		})
	}
}
