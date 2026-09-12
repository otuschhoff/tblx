package guimodel

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestGeneratedFilesAreCurrent(t *testing.T) {
	command := exec.Command("go", "run", "./internal/generate", "-check")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated files are stale: %v\n%s", err, output)
	}
}

func TestPayloadSchemaGoldenContract(t *testing.T) {
	content, err := os.ReadFile("schema/payload.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	if err := json.Unmarshal(content, &schema); err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"version", "title", "columns", "rows", "footer", "stats", "cellTones", "cellLinks"} {
		if _, ok := schema.Properties[property]; !ok {
			t.Errorf("schema lacks %q property", property)
		}
	}
	for _, legacy := range []string{"headers", "type", "muted"} {
		if _, ok := schema.Properties[legacy]; ok {
			t.Errorf("schema exposes legacy %q property", legacy)
		}
	}
	var version struct {
		Const int `json:"const"`
	}
	if err := json.Unmarshal(schema.Properties["version"], &version); err != nil {
		t.Fatal(err)
	}
	if version.Const != Version {
		t.Errorf("version const = %d, want %d", version.Const, Version)
	}
}
