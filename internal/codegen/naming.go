package codegen

import (
	"strings"
	"unicode"
)

// exported capitalises the first rune → Go exported identifier.
func exported(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// unexported lowercases the first rune → Go unexported identifier.
func unexported(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

// toSnakeCase converts CamelCase / PascalCase → snake_case.
//
//	UserProfile  →  user_profile
//	OrderItem    →  order_item
func toSnakeCase(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := rs[i-1]
				nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
				if unicode.IsLower(prev) || nextLower {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// plural produces a naive English plural used in URL paths and table names.
//
//	User     →  users
//	Category →  categories
//	Box      →  boxes
func plural(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.HasSuffix(s, "y") && len(s) > 1 && !isVowel(rune(s[len(s)-2])):
		return s[:len(s)-1] + "ies"
	case strings.HasSuffix(s, "s") || strings.HasSuffix(s, "x") ||
		strings.HasSuffix(s, "z") || strings.HasSuffix(s, "ch") ||
		strings.HasSuffix(s, "sh"):
		return s + "es"
	default:
		return s + "s"
	}
}

func isVowel(r rune) bool { return strings.ContainsRune("aeiouAEIOU", r) }

// routeBase returns the URL path prefix for a resource.
//
//	User      →  /users
//	OrderItem →  /order_items
func routeBase(name string) string {
	return "/" + plural(toSnakeCase(name))
}

// recv returns a canonical single-letter receiver name for a type.
func recv(typeName string) string {
	lower := strings.ToLower(typeName)
	switch {
	case strings.HasSuffix(lower, "repository"):
		return "r"
	case strings.HasSuffix(lower, "handler"):
		return "h"
	case strings.HasSuffix(lower, "service"):
		return "s"
	default:
		rs := []rune(typeName)
		if len(rs) > 0 {
			return strings.ToLower(string(rs[0]))
		}
		return "v"
	}
}
