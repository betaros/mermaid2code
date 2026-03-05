package codegen

import "strings"

// goType converts a Mermaid / Java-style type string to an idiomatic Go type.
// Generic notation uses <…>; tilde generics (List~T~) are already converted
// to <…> upstream by the parser.
func goType(raw string) string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return ""
	}

	// Already Go-style slice prefix
	if strings.HasPrefix(t, "[]") {
		return "[]" + goType(t[2:])
	}
	// Java-style array suffix: String[]
	if strings.HasSuffix(t, "[]") {
		return "[]" + goType(t[:len(t)-2])
	}

	// Generic: List<String>, Map<K,V>, Optional<T>
	if idx := strings.Index(t, "<"); idx >= 0 && strings.HasSuffix(t, ">") {
		outer := strings.ToLower(t[:idx])
		inner := t[idx+1 : len(t)-1]
		parts := splitGenericArgs(inner)
		switch outer {
		case "list", "arraylist", "linkedlist", "set", "hashset", "collection":
			if len(parts) > 0 {
				return "[]" + goType(strings.TrimSpace(parts[0]))
			}
		case "map", "hashmap", "linkedhashmap", "treemap":
			if len(parts) == 2 {
				return "map[" + goType(strings.TrimSpace(parts[0])) + "]" +
					goType(strings.TrimSpace(parts[1]))
			}
		case "optional":
			if len(parts) > 0 {
				return "*" + goType(strings.TrimSpace(parts[0]))
			}
		}
		return "interface{}"
	}

	switch strings.ToLower(t) {
	case "string", "str":
		return "string"
	case "int", "integer", "int32":
		return "int"
	case "int64", "long":
		return "int64"
	case "int16", "short":
		return "int16"
	case "uint", "uint32":
		return "uint"
	case "uint64":
		return "uint64"
	case "float", "float32":
		return "float32"
	case "float64", "double", "decimal", "numeric":
		return "float64"
	case "bool", "boolean":
		return "bool"
	case "byte":
		return "byte"
	case "void", "none":
		return ""
	case "any", "object", "interface{}":
		return "interface{}"
	case "date", "datetime", "time", "timestamp":
		return "time.Time"
	case "uuid":
		return "uuid.UUID"
	case "json", "jsonb":
		return "json.RawMessage"
	case "bytes", "blob", "binary":
		return "[]byte"
	}

	// User-defined type → exported Go name
	return exported(t)
}

// splitGenericArgs splits "String, Map<int,bool>" by top-level commas only.
func splitGenericArgs(s string) []string {
	depth, start := 0, 0
	var parts []string
	for i, ch := range s {
		switch ch {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

// bareTypeName strips [], * and package prefix to get the root type name.
//
//	[]User     →  User
//	*Category  →  Category
//	time.Time  →  Time
func bareTypeName(t string) string {
	t = strings.TrimPrefix(t, "[]")
	t = strings.TrimPrefix(t, "*")
	if dot := strings.LastIndex(t, "."); dot >= 0 {
		t = t[dot+1:]
	}
	return t
}

// goBuiltins is the set of type names that must NOT be treated as model
// references when they appear as field types.
var goBuiltins = map[string]bool{
	"string": true, "int": true, "int64": true, "int32": true, "int16": true,
	"uint": true, "uint64": true, "uint32": true,
	"float32": true, "float64": true,
	"bool": true, "byte": true, "rune": true,
	"interface{}": true, "[]byte": true,
	// stdlib types (bare name after stripping package)
	"Time": true, "UUID": true, "RawMessage": true,
}

func isGoBuiltin(name string) bool { return goBuiltins[name] }

// gormColumnTag returns a minimal gorm struct tag for a plain (non-relation) field.
func gormColumnTag(fieldName, goTyp string) string {
	col := toSnakeCase(fieldName)
	if goTyp == "uuid.UUID" {
		return `gorm:"column:` + col + `;type:uuid;default:gen_random_uuid()"`
	}
	return `gorm:"column:` + col + `"`
}

// jsonFieldTag returns a json struct tag using camelCase.
func jsonFieldTag(fieldName string) string {
	return `json:"` + unexported(fieldName) + `"`
}

// zeroValue returns a Go zero / empty return value expression for a type.
func zeroValue(t string) string {
	if t == "" {
		return ""
	}
	switch t {
	case "bool":
		return "false"
	case "string":
		return `""`
	case "error":
		return "nil"
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "byte", "rune":
		return "0"
	}
	if strings.HasPrefix(t, "*") || strings.HasPrefix(t, "[]") ||
		strings.HasPrefix(t, "map[") || t == "interface{}" {
		return "nil"
	}
	// named type → zero struct / value
	return t + "{}"
}
