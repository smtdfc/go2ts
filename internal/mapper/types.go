package mapper

import (
	"go/token"
	"go/types"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/model"
)

type typeMapper struct {
	opt          Options
	diag         *diag.Collector
	fset         *token.FileSet
	declared     map[types.Object]bool
	packages     map[string]string
	placeholders map[string]bool
}

func newTypeMapper(opt Options, d *diag.Collector, fset *token.FileSet, declared map[types.Object]bool, packages map[string]string) *typeMapper {
	if fset == nil {
		fset = token.NewFileSet()
	}
	return &typeMapper{
		opt: opt, diag: d, fset: fset, declared: declared,
		packages: packages, placeholders: map[string]bool{},
	}
}

func (m *typeMapper) mapType(t types.Type, pos token.Pos) model.Type {
	if t == nil {
		return model.Primitive{Name: "unknown"}
	}
	t = types.Unalias(t)
	switch v := t.(type) {
	case *types.Basic:
		return m.mapBasic(v, pos)
	case *types.Pointer:
		return model.Nullable{Elem: m.mapType(v.Elem(), pos)}
	case *types.Slice:
		if isByte(v.Elem()) {
			return model.Primitive{Name: "string"}
		}
		return model.Array{Elem: m.mapType(v.Elem(), pos)}
	case *types.Array:
		if isByte(v.Elem()) {
			return model.Primitive{Name: "string"}
		}
		return model.Array{Elem: m.mapType(v.Elem(), pos)}
	case *types.Map:
		return m.mapMap(v, pos)
	case *types.Struct:
		return model.Object{Fields: m.mapFields(v, pos)}
	case *types.Named:
		return m.mapNamed(v, pos)
	case *types.TypeParam:
		return model.Param{Name: v.Obj().Name()}
	case *types.Interface:
		return m.mapInterfaceType(v, pos)
	case *types.Union:
		return m.mapUnionType(v, pos)
	case *types.Signature, *types.Chan, *types.Tuple:
		m.warn(pos, "unsupported Go type %s; mapped to unknown", t)
		return model.Primitive{Name: "unknown"}
	default:
		m.warn(pos, "unsupported Go type %T; mapped to unknown", t)
		return model.Primitive{Name: "unknown"}
	}
}

func (m *typeMapper) mapBasic(v *types.Basic, pos token.Pos) model.Type {
	switch v.Kind() {
	case types.Bool, types.UntypedBool:
		return model.Primitive{Name: "boolean"}
	case types.String, types.UntypedString:
		return model.Primitive{Name: "string"}
	case types.Int64, types.Uint64, types.UntypedInt:
		return m.mapInt64()
	case types.Int, types.Int8, types.Int16, types.Int32,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uintptr,
		types.Float32, types.Float64, types.UntypedFloat:
		return model.Primitive{Name: "number"}
	case types.Complex64, types.Complex128, types.UntypedComplex:
		m.warn(pos, "complex type %s has no direct TypeScript equivalent; mapped to unknown", v.Name())
		return model.Primitive{Name: "unknown"}
	case types.UnsafePointer:
		m.warn(pos, "unsafe.Pointer mapped to unknown")
		return model.Primitive{Name: "unknown"}
	case types.UntypedNil:
		return model.Primitive{Name: "null"}
	default:
		m.warn(pos, "unsupported basic type %s", v.Name())
		return model.Primitive{Name: "unknown"}
	}
}

func (m *typeMapper) mapInt64() model.Type {
	switch m.opt.Int64As {
	case model.Int64String:
		return model.Primitive{Name: "string"}
	case model.Int64BigInt:
		return model.Primitive{Name: "bigint"}
	default:
		return model.Primitive{Name: "number"}
	}
}

func (m *typeMapper) mapMap(v *types.Map, pos token.Pos) model.Type {
	key := m.mapType(v.Key(), pos)
	switch key.(type) {
	case model.Primitive:
		if key.(model.Primitive).Name != "string" && key.(model.Primitive).Name != "number" && key.(model.Primitive).Name != "bigint" {
			m.warn(pos, "map key %s is not string or number; using string", v.Key())
			key = model.Primitive{Name: "string"}
		}
	case model.Named, model.Param:
	default:
		m.warn(pos, "map key %s is not string or number; using string", v.Key())
		key = model.Primitive{Name: "string"}
	}
	return model.Record{Key: key, Value: m.mapType(v.Elem(), pos)}
}

func (m *typeMapper) mapNamed(v *types.Named, pos token.Pos) model.Type {
	obj := v.Obj()
	fullName := typeName(obj)
	if override, ok := m.opt.TypeMappings[fullName]; ok {
		return model.Raw{Code: override}
	}
	if obj.Pkg() == nil {
		return m.mapType(v.Underlying(), pos)
	}
	switch fullName {
	case "time.Time":
		if m.opt.DateAs == model.DateJS {
			return model.Named{Name: "Date", Pkg: "Date", ImportPath: "Date"}
		}
		return model.Primitive{Name: "string"}
	case "time.Duration":
		return model.Primitive{Name: "number"}
	case "encoding/json.RawMessage":
		return model.Primitive{Name: "unknown"}
	case "encoding/json.Number":
		return model.Union{Members: []model.Type{model.Primitive{Name: "number"}, model.Primitive{Name: "string"}}}
	}
	if fullName != "encoding/json.RawMessage" && hasMarshalMethod(v) {
		return model.Primitive{Name: "string"}
	}

	var args []model.Type
	for i := 0; i < v.TypeArgs().Len(); i++ {
		args = append(args, m.mapType(v.TypeArgs().At(i), pos))
	}
	named := model.Named{Name: obj.Name(), Args: args}
	if m.declared[obj] {
		named.Pkg = obj.Pkg().Name()
		named.ImportPath = obj.Pkg().Path()
		return named
	}
	if iface, ok := v.Underlying().(*types.Interface); ok {
		return m.mapInterfaceType(iface, pos)
	}
	named.Pkg = obj.Pkg().Name()
	named.ImportPath = obj.Pkg().Path()
	m.placeholders[named.Name] = true
	return named
}

func typeName(obj types.Object) string {
	if obj.Pkg() == nil {
		return obj.Name()
	}
	return obj.Pkg().Path() + "." + obj.Name()
}

func isByte(t types.Type) bool {
	basic, ok := t.(*types.Basic)
	return ok && (basic.Kind() == types.Byte || basic.Kind() == types.Uint8)
}

func hasMarshalMethod(t types.Type) bool {
	for _, name := range []string{"MarshalJSON", "MarshalText"} {
		if lookupMethod(t, name) {
			return true
		}
	}
	return false
}

func lookupMethod(t types.Type, name string) bool {
	methodSet := types.NewMethodSet(t)
	selection := methodSet.Lookup(nil, name)
	if selection == nil {
		methodSet = types.NewMethodSet(types.NewPointer(t))
		selection = methodSet.Lookup(nil, name)
	}
	if selection == nil {
		return false
	}
	sig, ok := selection.Obj().Type().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 2 {
		return false
	}
	results := sig.Results()
	return types.Identical(results.At(0).Type(), types.NewSlice(types.Typ[types.Byte])) &&
		types.Identical(results.At(1).Type(), types.Universe.Lookup("error").Type())
}

func (m *typeMapper) warn(pos token.Pos, format string, args ...any) {
	m.diag.Warn(m.fset.Position(pos), format, args...)
}
