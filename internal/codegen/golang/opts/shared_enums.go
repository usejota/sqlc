package opts

import "fmt"

// SharedEnumsFile is the name a generator gives the file with the shared
// enums. It goes to OutputSharedEnumsPath, not to Out.
const SharedEnumsFile = "shared_enums/models.go"

// SharedEnums lists the enums that several packages use, and the one Go
// package that declares them.
type SharedEnums struct {
	Import  string   `json:"import" yaml:"import"`
	Package string   `json:"package,omitempty" yaml:"package"`
	Enums   []string `json:"enums" yaml:"enums"`

	// GoNames holds the Go names of the listed enums that the schema has, and
	// those of their Null types.
	GoNames map[string]struct{} `json:"-" yaml:"-"`
}

// Qualifier is the package name that a reference to a shared enum carries.
func (s *SharedEnums) Qualifier() string {
	if s.Package != "" {
		return s.Package
	}
	name, _ := generatePackageID(s.Import)
	return name
}

// ImportAlias is the name to import the package by, or empty when the last
// element of its path already is its name.
func (s *SharedEnums) ImportAlias() string {
	if s.Package != "" {
		return s.Package
	}
	if name, needsAlias := generatePackageID(s.Import); needsAlias {
		return name
	}
	return ""
}

func validateSharedEnums(opts *Options) error {
	if opts.SharedEnums == nil {
		if opts.OutputSharedEnumsPath != "" {
			return fmt.Errorf("invalid options: output_shared_enums_path requires shared_enums")
		}
		return nil
	}
	if opts.SharedEnums.Import == "" {
		return fmt.Errorf("invalid options: shared_enums requires an import path")
	}
	if len(opts.SharedEnums.Enums) == 0 {
		return fmt.Errorf("invalid options: shared_enums lists no enums")
	}
	if path := opts.OutputSharedEnumsPath; path != "" && (path == opts.Out || path == opts.OutputModelsPath) {
		return fmt.Errorf("invalid options: output_shared_enums_path must be a directory of its own")
	}
	return nil
}
