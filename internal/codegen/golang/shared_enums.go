package golang

import (
	"fmt"
	"slices"

	"github.com/sqlc-dev/sqlc/internal/codegen/golang/goast"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/gotype"
	"github.com/sqlc-dev/sqlc/internal/codegen/golang/opts"
	"github.com/sqlc-dev/sqlc/internal/plugin"
)

// splitSharedEnums separates the enums that this package declares from the
// ones it takes from the shared package, and records the Go names of the
// latter in the options for columnType and paramType.
func splitSharedEnums(req *plugin.GenerateRequest, options *opts.Options, enums []Enum) (own, shared []Enum, err error) {
	if options.SharedEnums == nil {
		return enums, nil, nil
	}
	found := map[string]bool{}
	goNames := map[string]struct{}{}
	for _, enum := range enums {
		i := slices.IndexFunc(options.SharedEnums.Enums, func(name string) bool {
			return namesType(name, enum.Type, req.Catalog.DefaultSchema)
		})
		if i < 0 {
			own = append(own, enum)
			continue
		}
		shared = append(shared, enum)
		found[options.SharedEnums.Enums[i]] = true
		goNames[enum.Name] = struct{}{}
		goNames["Null"+enum.Name] = struct{}{}
	}
	options.SharedEnums.GoNames = goNames

	// A global list also reaches blocks with another schema, so only the
	// block that writes the enums needs to have them all.
	if options.OutputSharedEnumsPath != "" {
		for _, name := range options.SharedEnums.Enums {
			if !found[name] {
				return nil, nil, fmt.Errorf("shared_enums: no enum is named %q", name)
			}
		}
	}
	return own, shared, nil
}

// columnType is gotype.ForColumn with the shared enums qualified.
func columnType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) goast.Expr {
	return qualifySharedEnum(gotype.ForColumn(req, options, col), options.SharedEnums)
}

// paramType is gotype.ForParam with the shared enums qualified.
func paramType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) goast.Expr {
	return qualifySharedEnum(gotype.ForParam(req, options, col), options.SharedEnums)
}

// qualifySharedEnum also reaches an override that names a shared enum without
// an import. One that has an import is already qualified, and stays.
func qualifySharedEnum(t goast.Expr, shared *opts.SharedEnums) goast.Expr {
	if shared == nil {
		return t
	}
	return qualifyType(t, shared.GoNames, shared.Qualifier())
}

// sharedEnumsFile builds the file of the package that declares the shared
// enums.
func (g *generator) sharedEnumsFile(enums []Enum) *goast.File {
	f := g.file(g.Options.SharedEnums.Qualifier(), "")
	for _, e := range enums {
		f.Decls = append(f.Decls, g.enumDecls(e)...)
	}
	return f
}
