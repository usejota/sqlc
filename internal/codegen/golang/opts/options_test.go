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
		{
			name:    "shared_enums in the package",
			options: `{"package": "db", "out": "db", "output_shared_enums_path": "enums", "shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
		},
		{
			name:    "shared_enums in the global options",
			options: `{"package": "db", "out": "db", "output_shared_enums_path": "enums"}`,
			global:  `{"shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
		},
		{
			name:    "shared_enums in both",
			options: `{"package": "db", "shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
			global:  `{"shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
			want:    "invalid options: shared_enums is set both globally and for package db",
		},
		{
			name:    "shared_enums without an import path",
			options: `{"package": "db", "shared_enums": {"enums": ["mood"]}}`,
			want:    "invalid options: shared_enums requires an import path",
		},
		{
			name:    "shared_enums without enums",
			options: `{"package": "db", "shared_enums": {"import": "example.com/enums"}}`,
			want:    "invalid options: shared_enums lists no enums",
		},
		{
			name:    "output_shared_enums_path without shared_enums",
			options: `{"package": "db", "output_shared_enums_path": "enums"}`,
			want:    "invalid options: output_shared_enums_path requires shared_enums",
		},
		{
			name:    "shared enums written over the queries",
			options: `{"package": "db", "out": "db", "output_shared_enums_path": "db", "shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
			want:    "invalid options: output_shared_enums_path must be a directory of its own",
		},
		{
			name:    "shared enums written over the models",
			options: `{"package": "db", "out": "db", "output_models_path": "models", "output_models_import": "example.com/models", "output_shared_enums_path": "models", "shared_enums": {"import": "example.com/enums", "enums": ["mood"]}}`,
			want:    "invalid options: output_shared_enums_path must be a directory of its own",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseAndValidate(tc.options, tc.global); got != tc.want {
				t.Errorf("got error %q, want %q", got, tc.want)
			}
		})
	}
}
