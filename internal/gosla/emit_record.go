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

// Share the existing flat record layout proof with scalar value methods.
// No generics, embedded, blank, owning, or target-name-colliding fields.
func localNamedScalarRecord(t types.Type) (*types.Named, *types.Struct) {
	named, ok := t.(*types.Named)
	if !ok {
		return nil, nil
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Pkg().Path() != "main" || obj.Parent() != obj.Pkg().Scope() {
		return nil, nil
	}
	if args := named.TypeArgs(); args != nil && args.Len() != 0 {
		return nil, nil
	}
	if params := named.TypeParams(); params != nil && params.Len() != 0 {
		return nil, nil
	}
	record, ok := named.Underlying().(*types.Struct)
	if !ok || record.NumFields() == 0 {
		return nil, nil
	}
	seen := make(map[string]bool)
	for i := 0; i < record.NumFields(); i++ {
		field := record.Field(i)
		if field.Embedded() || field.Name() == "_" || parallelScalar(field.Type()) == "" {
			return nil, nil
		}
		name := fieldName(field.Name())
		if seen[name] {
			return nil, nil
		}
		seen[name] = true
	}
	return named, record
}

// A single zero declaration can use the same fresh literal as before.
func (e *emitter) zeroNamedScalarRecord(t types.Type) (string, bool) {
	named, record := localNamedScalarRecord(t)
	if record == nil {
		return "", false
	}
	values := make([]string, record.NumFields())
	for i := range values {
		val, ok := e.zeroValue(record.Field(i).Type())
		if !ok {
			return "", false
		}
		values[i] = val
	}
	return namedRecordLiteral(named.Obj().Name(), record, values), true
}
