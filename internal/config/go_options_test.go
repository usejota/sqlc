package config

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/xeipuuv/gojsonschema"
)

// Version 1 lists each option of a package again, so one can be left out of
// the copy to version 2.
func TestV1OmitUnusedStructsExcept(t *testing.T) {
	conf, err := ParseConfig(strings.NewReader(`{
  "version": "1",
  "packages": [{
    "path": "db", "engine": "postgresql", "schema": "schema.sql", "queries": "query.sql",
    "omit_unused_structs": true,
    "omit_unused_structs_except": ["mood", "other.person"]
  }]
}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"mood", "other.person"}
	if diff := cmp.Diff(want, conf.SQL[0].Gen.Go.OmitUnusedStructsExcept); diff != "" {
		t.Errorf("omit_unused_structs_except differs (-want +got):\n%s", diff)
	}
}

// Editors check a configuration against these schemas.
func TestJSONSchemaGoOptions(t *testing.T) {
	v1 := func(options string) string {
		return `{"version": "1", "packages": [{"path": "db", "engine": "postgresql", "schema": "s.sql", "queries": "q.sql", ` + options + `}]}`
	}
	v2 := func(options string) string {
		return `{"version": "2", "sql": [{"engine": "postgresql", "schema": "s.sql", "queries": "q.sql", "gen": {"go": {"package": "db", "out": "db", ` + options + `}}}]}`
	}
	for _, tc := range []struct {
		name   string
		schema string
		config string
		valid  bool
	}{
		{"v1 keep list", "v_one.json", v1(`"omit_unused_structs_except": ["mood"]`), true},
		{"v1 keep list is a string", "v_one.json", v1(`"omit_unused_structs_except": "mood"`), false},
		{"v2 keep list", "v_two.json", v2(`"omit_unused_structs_except": ["mood"]`), true},
		{"v2 keep list is a string", "v_two.json", v2(`"omit_unused_structs_except": "mood"`), false},
		{"v2 shared enums", "v_two.json", v2(`"output_shared_enums_path": "enums", "shared_enums": {"import": "example.com/enums", "package": "enums", "enums": ["mood"]}`), true},
		{"v2 shared enums without an import", "v_two.json", v2(`"shared_enums": {"enums": ["mood"]}`), false},
		{"v2 shared enums path is a list", "v_two.json", v2(`"output_shared_enums_path": ["enums"]`), false},
		{"v2 global shared enums", "v_two.json", `{"version": "2", "overrides": {"go": {"shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}}}`, true},
		{"v2 global shared enums without a list", "v_two.json", `{"version": "2", "overrides": {"go": {"shared_enums": {"import": "example.com/enums"}}}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema, err := os.ReadFile(tc.schema)
			if err != nil {
				t.Fatal(err)
			}
			result, err := gojsonschema.Validate(gojsonschema.NewBytesLoader(schema), gojsonschema.NewStringLoader(tc.config))
			if err != nil {
				t.Fatal(err)
			}
			if result.Valid() != tc.valid {
				t.Errorf("valid = %v, want %v: %v", result.Valid(), tc.valid, result.Errors())
			}
		})
	}
}
