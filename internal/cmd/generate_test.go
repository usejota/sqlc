package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Two packages that write the shared enums would overwrite each other, and
// which one wins would change from run to run.
func TestGenerateSharedEnumsTwice(t *testing.T) {
	dir := t.TempDir()
	for name, contents := range map[string]string{
		"schema.sql": "CREATE TYPE mood AS ENUM ('sad', 'happy'); CREATE TABLE person (id integer PRIMARY KEY, mood mood NOT NULL);",
		"query.sql":  "-- name: GetPerson :one\nSELECT * FROM person WHERE id = $1;\n",
		"sqlc.yaml": `
version: "2"
overrides: {go: {shared_enums: {import: "example.com/enums", enums: [mood]}}}
sql:
  - {engine: postgresql, schema: schema.sql, queries: query.sql, gen: {go: {out: a, output_shared_enums_path: enums}}}
  - {engine: postgresql, schema: schema.sql, queries: query.sql, gen: {go: {out: b, output_shared_enums_path: enums}}}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var stderr bytes.Buffer
	_, err := Generate(t.Context(), dir, "", &Options{Stderr: &stderr})
	if err == nil {
		t.Fatal("expected an error")
	}
	want := "more than one package writes " + filepath.Join(dir, "enums", "models.go")
	if !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
	}
}
