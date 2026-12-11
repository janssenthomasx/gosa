package gosla

import (
	"fmt"
	"go/types"
	"strings"
)

func namedRecordLiteral(name string, record *types.Struct, values []string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = fieldName(record.Field(i).Name()) + ": " + value
	}
	return fmt.Sprintf("%s { %s }", name, strings.Join(parts, ", "))
}

// A single zero declaration can use the same fresh literal as a record
// constructed explicitly. Keep other aggregate zero-value paths and
// records with nested or owning fields out of this profile.
func (e *emitter) zeroNamedScalarRecord(t types.Type) (string, bool) {
	named, ok := t.(*types.Named)
	if !ok {
		return "", false
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Pkg().Path() != "main" || obj.Parent() != obj.Pkg().Scope() {
		return "", false
	}
	if args := named.TypeArgs(); args != nil && args.Len() != 0 {
		return "", false
	}
	if params := named.TypeParams(); params != nil && params.Len() != 0 {
		return "", false
	}
	record, ok := named.Underlying().(*types.Struct)
	if !ok || record.NumFields() == 0 {
		return "", false
	}
	values := make([]string, record.NumFields())
	seen := make(map[string]bool)
	for i := range values {
		field := record.Field(i)
		if field.Embedded() || field.Name() == "_" || parallelScalar(field.Type()) == "" {
			return "", false
		}
		name := fieldName(field.Name())
		if seen[name] {
			return "", false
		}
		seen[name] = true
		val, ok := e.zeroValue(field.Type())
		if !ok {
			return "", false
		}
		values[i] = val
	}
	return namedRecordLiteral(obj.Name(), record, values), true
}
