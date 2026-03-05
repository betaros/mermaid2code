package codegen

import (
	"sort"
	"strings"

	mermaid "github.com/betaros/mermaid_parser/internal/mermaid"
)

// ---------------------------------------------------------------------------
// IR types
// ---------------------------------------------------------------------------

// FieldInfo is one struct field, ready for template rendering.
type FieldInfo struct {
	Name       string // exported Go name, e.g. "FirstName"
	GoType     string // resolved Go type, e.g. "string", "[]Order"
	GORMTag    string // full gorm:"…" tag value
	JSONTag    string // full json:"…" tag value
	IsRelation bool   // true → GoType references another diagram class
	IsSlice    bool   // true → has-many / many-to-many
	FKName     string // injected FK field name, e.g. "CategoryID"; empty for has-many
}

// MethodInfo is one method stub.
type MethodInfo struct {
	Name       string
	Params     []ParamInfo
	ReturnType string // empty = no return value (void)
	IsExported bool
}

// ParamInfo is one parameter in a MethodInfo.
type ParamInfo struct {
	Name   string
	GoType string
}

// EnumValueInfo is one constant in an enum type.
type EnumValueInfo struct {
	ConstName     string // e.g. "OrderStatusPending"
	ExplicitValue string // e.g. "0"; empty → use iota
	IsFirst       bool
}

// ModelInfo holds everything needed to generate files for one class.
type ModelInfo struct {
	Name        string // exported Go name
	TableName   string // snake_case plural, used for GORM + DB
	RoutePath   string // URL prefix, e.g. "/orders"
	ParentName  string // non-empty when this class inherits another
	Implements  []string
	IsEnum      bool
	IsInterface bool
	IsAbstract  bool
	EnumValues  []EnumValueInfo
	Fields      []FieldInfo  // non-method members (includes injected ID)
	Methods     []MethodInfo // method stubs
	NeedsTime   bool         // import "time"
	NeedsUUID   bool         // import "github.com/google/uuid"
	NeedsJSON   bool         // import "encoding/json"
}

// ProjectInfo is the root template context passed to every template.
type ProjectInfo struct {
	ModulePath string
	Models     []ModelInfo // concrete (non-enum, non-interface) classes
	Enums      []ModelInfo
	Interfaces []ModelInfo
	AllModels  []ModelInfo // Models + Enums + Interfaces
}

// ---------------------------------------------------------------------------
// Builder
// ---------------------------------------------------------------------------

// Build analyses a parsed diagram and returns a fully populated ProjectInfo.
func Build(diagram *mermaid.ClassDiagram, modulePath string) *ProjectInfo {
	// ── relation maps ───────────────────────────────────────────────────
	parentOf := map[string]string{}      // child → parent class name
	realizesMap := map[string][]string{} // class → interfaces it realizes
	modelSet := map[string]bool{}
	for n := range diagram.Classes {
		modelSet[n] = true
	}

	for _, rel := range diagram.Relations {
		l, r := rel.Left, rel.Right
		switch {
		// A <|-- B  or  B --|> A  →  B inherits A
		case r.RelationType == mermaid.RelationInheritance && l.RelationType == mermaid.RelationNone:
			parentOf[l.ClassName] = r.ClassName
		case l.RelationType == mermaid.RelationInheritance && r.RelationType == mermaid.RelationNone:
			parentOf[r.ClassName] = l.ClassName

		// A <|.. B  or  B ..|> A  →  B realizes interface A
		case r.RelationType == mermaid.RelationRealization && l.RelationType == mermaid.RelationNone:
			realizesMap[l.ClassName] = append(realizesMap[l.ClassName], r.ClassName)
		case l.RelationType == mermaid.RelationRealization && r.RelationType == mermaid.RelationNone:
			realizesMap[r.ClassName] = append(realizesMap[r.ClassName], l.ClassName)
		}
	}

	// ── convert each class (deterministic alphabetical order) ───────────
	names := make([]string, 0, len(diagram.Classes))
	for n := range diagram.Classes {
		names = append(names, n)
	}
	sort.Strings(names)

	proj := &ProjectInfo{ModulePath: modulePath}
	for _, name := range names {
		cls := diagram.Classes[name]
		mi := buildModelInfo(cls, parentOf, realizesMap, modelSet)
		proj.AllModels = append(proj.AllModels, mi)
		switch {
		case mi.IsEnum:
			proj.Enums = append(proj.Enums, mi)
		case mi.IsInterface:
			proj.Interfaces = append(proj.Interfaces, mi)
		default:
			proj.Models = append(proj.Models, mi)
		}
	}
	return proj
}

// buildModelInfo converts one ClassDef into a ModelInfo.
func buildModelInfo(
	cls *mermaid.ClassDef,
	parentOf map[string]string,
	realizesMap map[string][]string,
	modelSet map[string]bool,
) ModelInfo {
	mi := ModelInfo{
		Name:        exported(cls.Name),
		TableName:   plural(toSnakeCase(cls.Name)),
		RoutePath:   routeBase(cls.Name),
		IsEnum:      cls.IsEnum(),
		IsInterface: cls.IsInterface(),
		IsAbstract:  cls.IsAbstract(),
		ParentName:  exported(parentOf[cls.Name]),
		Implements:  realizesMap[cls.Name],
	}

	// Enum constants
	for i, ev := range cls.EnumValues {
		mi.EnumValues = append(mi.EnumValues, EnumValueInfo{
			ConstName:     mi.Name + exported(strings.ToLower(ev.Name)),
			ExplicitValue: ev.ExplicitValue,
			IsFirst:       i == 0,
		})
	}

	// Members
	hasID := false
	for _, mem := range cls.Members {
		if mem.IsMethod {
			mi.Methods = append(mi.Methods, buildMethodInfo(mem))
			continue
		}
		if strings.ToLower(mem.Name) == "id" {
			hasID = true
		}
		fi := buildFieldInfo(mem, modelSet)
		mi.Fields = append(mi.Fields, fi)
		// track required imports
		if strings.Contains(fi.GoType, "time.Time") {
			mi.NeedsTime = true
		}
		if strings.Contains(fi.GoType, "uuid.UUID") {
			mi.NeedsUUID = true
		}
		if strings.Contains(fi.GoType, "json.RawMessage") {
			mi.NeedsJSON = true
		}
	}

	// Inject uint primary key when the diagram omits an explicit ID field.
	// GORM's embedded gorm.Model already provides ID, CreatedAt, UpdatedAt,
	// DeletedAt — we only need this for classes that don't embed gorm.Model.
	// We inject it anyway so templates can show it clearly; the model template
	// uses gorm.Model embedding which brings its own ID.
	_ = hasID // gorm.Model always provides ID; no manual injection needed

	return mi
}

// buildFieldInfo converts one field MemberDef into a FieldInfo.
func buildFieldInfo(mem mermaid.MemberDef, modelSet map[string]bool) FieldInfo {
	name := exported(mem.Name)
	gt := goType(mem.FieldType)
	bare := bareTypeName(gt)

	fi := FieldInfo{Name: name, GoType: gt}

	if modelSet[bare] && !isGoBuiltin(bare) {
		// ── Relation field ─────────────────────────────────────────────
		fi.IsRelation = true
		fi.IsSlice = strings.HasPrefix(gt, "[]")

		if fi.IsSlice {
			// has-many: GORM infers FK as <OwnerName>ID on the child table.
			// We expose no FKName here because the FK lives on the OTHER side.
			fi.GORMTag = `gorm:"foreignKey:` + mi_fk(name, true) + `"`
		} else {
			// belongs-to / has-one: we inject a companion *uint FK field.
			fi.FKName = name + "ID"
			fi.GORMTag = `gorm:"foreignKey:` + fi.FKName + `"`
		}
		fi.JSONTag = `json:"` + unexported(name) + `"`
	} else {
		// ── Plain scalar field ──────────────────────────────────────────
		fi.GORMTag = gormColumnTag(mem.Name, gt)
		fi.JSONTag = jsonFieldTag(mem.Name)
	}
	return fi
}

// mi_fk derives a GORM foreign-key name from a field name.
//
//	"orders" (slice)  →  "OrderID"   (the FK column on the orders table)
//	"category"        →  "CategoryID"
func mi_fk(fieldName string, isSlice bool) string {
	n := exported(fieldName)
	if isSlice && strings.HasSuffix(n, "s") {
		n = n[:len(n)-1] // strip trailing 's': Orders → Order
	}
	return n + "ID"
}

// buildMethodInfo converts a method MemberDef into a MethodInfo.
func buildMethodInfo(mem mermaid.MemberDef) MethodInfo {
	isExp := mem.Visibility == mermaid.VisibilityPublic ||
		mem.Visibility == mermaid.VisibilityUnknown
	name := mem.Name
	if isExp {
		name = exported(name)
	} else {
		name = unexported(name)
	}
	mi := MethodInfo{
		Name:       name,
		ReturnType: goType(mem.ReturnType),
		IsExported: isExp,
	}
	for i, p := range mem.Params {
		pname := p.Name
		if pname == "" {
			pname = "arg" + string(rune('1'+i))
		}
		mi.Params = append(mi.Params, ParamInfo{
			Name:   unexported(pname),
			GoType: goType(p.TypeHint),
		})
	}
	return mi
}
