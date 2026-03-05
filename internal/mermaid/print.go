package mermaid

import (
	"fmt"
	"strings"
)

// PrettyPrint returns a human-readable debug representation of a ClassDiagram.
func PrettyPrint(d *ClassDiagram) string {
	var sb strings.Builder
	w := func(s string) { sb.WriteString(s); sb.WriteByte('\n') }
	wf := func(f string, a ...any) { w(fmt.Sprintf(f, a...)) }

	w(strings.Repeat("=", 60))
	wf("  CLASS DIAGRAM  title=%q  direction=%s", d.Title, d.Direction)
	w(strings.Repeat("=", 60))

	// Namespaces
	if len(d.Namespaces) > 0 {
		w("\n── Namespaces ──")
		for _, ns := range d.Namespaces {
			wf("  namespace %s: [%s]", ns.Name, strings.Join(ns.Classes, ", "))
		}
	}

	// Classes
	w("\n── Classes ──")
	for _, cls := range d.Classes {
		var parts []string
		if cls.Annotation != nil {
			parts = append(parts, fmt.Sprintf("  <<%s>>", cls.Annotation.Value))
		}
		if cls.Label != "" {
			parts = append(parts, fmt.Sprintf("  label=%q", cls.Label))
		}
		if cls.Namespace != "" {
			parts = append(parts, fmt.Sprintf("  ns=%s", cls.Namespace))
		}
		if len(cls.CSSClasses) > 0 {
			parts = append(parts, fmt.Sprintf("  css=[%s]", strings.Join(cls.CSSClasses, ",")))
		}
		if cls.Style != "" {
			parts = append(parts, fmt.Sprintf("  style=%q", cls.Style))
		}
		wf("\n  class %s%s", cls.Name, strings.Join(parts, ""))

		if len(cls.EnumValues) > 0 {
			w("    enum values:")
			for _, ev := range cls.EnumValues {
				if ev.ExplicitValue != "" {
					wf("      %s = %s", ev.Name, ev.ExplicitValue)
				} else {
					wf("      %s", ev.Name)
				}
			}
		}

		for _, m := range cls.Members {
			kind := "field"
			if m.IsMethod {
				kind = "method"
			}
			clf := ""
			if m.Classifier != ClassifierNone {
				clf = fmt.Sprintf("[%s]", m.Classifier)
			}
			if m.IsMethod {
				var ps []string
				for _, p := range m.Params {
					ps = append(ps, strings.TrimSpace(p.TypeHint+" "+p.Name))
				}
				ret := ""
				if m.ReturnType != "" {
					ret = " → " + m.ReturnType
				}
				wf("    %s %s(%s)%s %s  [%s]",
					m.Visibility, m.Name, strings.Join(ps, ", "), ret, clf, kind)
			} else {
				wf("    %s %s %s %s  [%s]",
					m.Visibility, m.FieldType, m.Name, clf, kind)
			}
		}

		for _, note := range cls.Notes {
			wf("    note: %q", note)
		}
	}

	// Relations
	w("\n── Relations ──")
	for _, r := range d.Relations {
		cardL := ""
		if r.Left.Cardinality != "" {
			cardL = fmt.Sprintf("%q ", r.Left.Cardinality)
		}
		cardR := ""
		if r.Right.Cardinality != "" {
			cardR = fmt.Sprintf(" %q", r.Right.Cardinality)
		}
		lbl := ""
		if r.Label != "" {
			lbl = " : " + r.Label
		}
		wf("  %s %s%s%s%s%s %s%s",
			r.Left.ClassName, cardL,
			r.Left.RelationType, r.LinkStyle, r.Right.RelationType,
			cardR, r.Right.ClassName, lbl)
	}

	// Lollipops
	if len(d.Lollipops) > 0 {
		w("\n── Lollipop Interfaces ──")
		for _, lo := range d.Lollipops {
			wf("  ()-- %s → %s", lo.InterfaceName, lo.ClassName)
		}
	}

	// Notes
	if len(d.Notes) > 0 {
		w("\n── Notes ──")
		for _, note := range d.Notes {
			if note.ClassName != "" {
				wf("  note for %s: %q", note.ClassName, note.Text)
			} else {
				wf("  note: %q", note.Text)
			}
		}
	}

	// Interactions
	if len(d.Interactions) > 0 {
		w("\n── Interactions ──")
		for _, ia := range d.Interactions {
			tip := ""
			if ia.Tooltip != "" {
				tip = fmt.Sprintf("  tip=%q", ia.Tooltip)
			}
			wf("  %s %s → %s%s", ia.Action, ia.ClassName, ia.Reference, tip)
		}
	}

	// ClassDef styles
	if len(d.ClassDefStyles) > 0 {
		w("\n── ClassDef Styles ──")
		for _, cd := range d.ClassDefStyles {
			wf("  classDef %s: %s", cd.Name, cd.Style)
		}
	}

	// CSS assignments
	if len(d.CSSClassAssignments) > 0 {
		w("\n── CSS Class Assignments ──")
		for _, ca := range d.CSSClassAssignments {
			wf("  cssClass [%s] → %s", strings.Join(ca.ClassNames, ","), ca.CSSClass)
		}
	}

	return sb.String()
}
