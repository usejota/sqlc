package opts

import (
	"testing"

	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// parseAndValidate returns the error that the generator reports for the
// options of a package and the global ones, both as JSON.
func parseAndValidate(options, global string) string {
	parsed, err := Parse(&plugin.GenerateRequest{
		Settings:      &plugin.Settings{Engine: "postgresql"},
		Catalog:       &plugin.Catalog{DefaultSchema: "public"},
		PluginOptions: []byte(options),
		GlobalOptions: []byte(global),
	})
	if err == nil {
		err = ValidateOpts(parsed)
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

func TestValidateOptions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options string
		global  string
		want    string
	}{
		{
			name:    "omit_unused_structs_except with omit_unused_structs",
			options: `{"package": "db", "omit_unused_structs": true, "omit_unused_structs_except": ["mood"]}`,
		},
		{
			name:    "omit_unused_structs_except without omit_unused_structs",
			options: `{"package": "db", "omit_unused_structs_except": ["mood"]}`,
			want:    "invalid options: omit_unused_structs_except requires omit_unused_structs",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseAndValidate(tc.options, tc.global); got != tc.want {
				t.Errorf("got error %q, want %q", got, tc.want)
			}
		})
	}
}
