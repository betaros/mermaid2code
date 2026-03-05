package mermaid

import (
	"regexp"
	"strings"
)

// ---------------------------------------------------------------------------
// Compiled regex patterns
// ---------------------------------------------------------------------------

var (
	// Front-matter
	reFMStart = regexp.MustCompile(`^---\s*$`)
	reFMTitle = regexp.MustCompile(`^title\s*:\s*(.+)$`)
	reFMEnd   = regexp.MustCompile(`^---\s*$`)

	// diagram direction statement
	reDirection = regexp.MustCompile(`(?i)^\s*direction\s+(TB|BT|LR|RL)\s*$`)

	// namespace block opener:  namespace Transport {
	reNSStart = regexp.MustCompile(`^\s*namespace\s+(\S+)\s*\{?\s*$`)

	// class declaration – all variants:
	//   class Foo
	//   class Foo {
	//   class Foo["My Label"] {
	//   class Foo~T~ {
	//   class Foo:::cssClass {
	//   class Foo["label"]:::cssClass {
	// Groups: 1=name, 2=generic(optional), 3=label(optional), 4=full:::css, 5=cssName, 6={
	reClassDecl = regexp.MustCompile(
		`^\s*class\s+` +
			`(\w[\w\-]*)` + // 1: identifier
			`(?:~([^~]+)~)?` + // 2: generic ~T~
			`(?:\["([^"]+)"\])?` + // 3: ["label"]
			`(:::(\w+))?` + // 4: :::css full, 5: css name
			`\s*(\{?)\s*$`, // 6: optional {
	)

	// stereotype inside a class block or as colon-value:  <<Interface>>
	reStereotype = regexp.MustCompile(`^\s*<<\s*([^>]+?)\s*>>\s*$`)

	// external annotation:  <<Interface>> ClassName
	reAnnotExt = regexp.MustCompile(`^\s*<<\s*([^>]+?)\s*>>\s+(\w[\w\-]*)\s*$`)

	// colon-style member:  ClassName : +String name
	reColonMember = regexp.MustCompile(`^\s*(\w[\w\-]*)\s*:\s*(.+)\s*$`)

	// tilde generics:  List~int~  →  List<int>
	reTildeGeneric = regexp.MustCompile(`~([^~]+)~`)

	// visibility prefix: + - # ~
	reVisibility = regexp.MustCompile(`^([+\-#~])(.*)`)

	// trailing classifier: * or $
	reClassifier = regexp.MustCompile(`^(.*?)([*$])\s*$`)

	// method:  name(params) [returnType] [classifier]
	reMethod = regexp.MustCompile(
		`^(\w+)` + // 1: name
			`\(([^)]*)\)` + // 2: params
			`(?:\s+([\w<>\[\], ]+?))?` + // 3: return type (optional)
			`(?:\s*([*$]))?` + // 4: classifier (optional)
			`\s*$`,
	)

	// field:  Type name [$]
	reField = regexp.MustCompile(
		`^([\w<>\[\], ]+?)\s+` + // 1: type
			`(\w+)` + // 2: name
			`(?:\s*(\$))?` + // 3: static classifier (optional)
			`\s*$`,
	)

	// enum value:  NAME  or  NAME = value  (must start uppercase)
	reEnumValue = regexp.MustCompile(`^\s*([A-Z]\w*)(?:\s*=\s*(\S+))?\s*$`)

	// ---- relations ----
	// Pattern: ClassA ["card1"] leftType link rightType ["card2"] ClassB [: label]
	// leftType  : <|  *  o  <  (empty)
	// rightType : |>  *  o  >  <|  (empty)
	// link      : --  ..
	reRelation = regexp.MustCompile(
		`^\s*(\w[\w\-]*)\s*` + // 1: classA
			`(?:"([^"]*)")?\s*` + // 2: cardinality left (optional)
			`(<\||\*|o|<|)` + // 3: left arrow type
			`(--|\.\.)+` + // 4: link style (-- or ..)
			`(\|>|\*|o|>|<\||)` + // 5: right arrow type
			`\s*(?:"([^"]*)")?\s*` + // 6: cardinality right (optional)
			`(\w[\w\-]*)\s*` + // 7: classB
			`(?::\s*(.+?))?\s*$`, // 8: label (optional)
	)

	// lollipop:  bar ()-- foo
	reLollipopL = regexp.MustCompile(`^\s*(\w[\w\-]*)\s*\(\)--\s*(\w[\w\-]*)\s*$`)
	// lollipop:  foo --() bar
	reLollipopR = regexp.MustCompile(`^\s*(\w[\w\-]*)\s*--\(\)\s*(\w[\w\-]*)\s*$`)

	// notes
	reNote    = regexp.MustCompile(`^\s*note\s+"([^"]+)"\s*$`)
	reNoteFor = regexp.MustCompile(`^\s*note\s+for\s+(\w[\w\-]*)\s+"([^"]+)"\s*$`)

	// interactions
	reClickHref = regexp.MustCompile(`^\s*(?:click|link)\s+(\w[\w\-]*)\s+(?:href\s+)?"([^"]+)"(?:\s+"([^"]+)")?\s*$`)
	reClickCall = regexp.MustCompile(`^\s*click\s+(\w[\w\-]*)\s+(?:call\s+)?(\w[\w\-]*\(\)?)(?:\s+"([^"]+)")?\s*$`)

	// styling
	reStyle    = regexp.MustCompile(`^\s*style\s+(\w[\w\-]*)\s+(.+)$`)
	reClassDef = regexp.MustCompile(`^\s*classDef\s+(\S+)\s+(.+)$`)
	reCSSClass = regexp.MustCompile(`^\s*cssClass\s+"([^"]+)"\s+(\S+)\s*$`)

	// standalone CSS shorthand:  Foo:::myStyle
	reCSSInline = regexp.MustCompile(`^\s*(\w[\w\-]*):::(\w+)\s*$`)
)

// ---------------------------------------------------------------------------
// Helper functions
// ---------------------------------------------------------------------------

// tildeToAngle converts List~int~ → List<int> for uniform internal handling.
func tildeToAngle(s string) string {
	return reTildeGeneric.ReplaceAllString(s, "<$1>")
}

// parseVisibility splits the leading visibility character from the rest of the token.
func parseVisibility(token string) (Visibility, string) {
	m := reVisibility.FindStringSubmatch(token)
	if m == nil {
		return VisibilityUnknown, token
	}
	vis := map[string]Visibility{
		"+": VisibilityPublic,
		"-": VisibilityPrivate,
		"#": VisibilityProtected,
		"~": VisibilityPackage,
	}
	if v, ok := vis[m[1]]; ok {
		return v, m[2]
	}
	return VisibilityUnknown, token
}

// parseClassifier strips a trailing * or $ classifier from the token.
func parseClassifier(token string) (Classifier, string) {
	m := reClassifier.FindStringSubmatch(token)
	if m == nil {
		return ClassifierNone, token
	}
	cls := map[string]Classifier{"*": ClassifierAbstract, "$": ClassifierStatic}
	if c, ok := cls[m[2]]; ok {
		return c, m[1]
	}
	return ClassifierNone, token
}

// parseParams splits a raw parameter string into a slice of ParamDef.
func parseParams(raw string) []ParamDef {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var params []ParamDef
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tokens := strings.Fields(part)
		if len(tokens) >= 2 {
			params = append(params, ParamDef{
				TypeHint: tildeToAngle(tokens[0]),
				Name:     tokens[1],
			})
		} else {
			params = append(params, ParamDef{Name: tokens[0]})
		}
	}
	return params
}

// parseAnnotation converts a raw stereotype string to an Annotation.
func parseAnnotation(raw string) *Annotation {
	lower := strings.ToLower(strings.TrimSpace(raw))
	kindMap := map[string]AnnotationType{
		"interface":   AnnotationInterface,
		"abstract":    AnnotationAbstract,
		"service":     AnnotationService,
		"enumeration": AnnotationEnumeration,
		"enum":        AnnotationEnum,
	}
	kind := AnnotationCustom
	if k, ok := kindMap[lower]; ok {
		kind = k
	}
	return &Annotation{Kind: kind, Value: strings.TrimSpace(raw)}
}

// parseMemberLine parses a single class member line into a MemberDef.
// Returns nil if the line is empty or unparseable as a member.
func parseMemberLine(rawLine string) *MemberDef {
	line := strings.TrimSpace(rawLine)
	if line == "" {
		return nil
	}

	// Strip visibility prefix
	vis, rest := parseVisibility(line)
	rest = strings.TrimSpace(rest)

	// Strip trailing classifier
	clf, rest := parseClassifier(rest)
	rest = strings.TrimSpace(rest)

	// Normalise tilde generics
	rest = tildeToAngle(rest)

	// Method? (has parentheses)
	if strings.Contains(rest, "(") {
		m := reMethod.FindStringSubmatch(rest)
		if m == nil {
			// Unparseable method – return as-is
			return &MemberDef{Raw: rawLine, Name: rest, IsMethod: true,
				Visibility: vis, Classifier: clf}
		}
		// Classifier may also be at end of method pattern
		if m[4] != "" && clf == ClassifierNone {
			if m[4] == "*" {
				clf = ClassifierAbstract
			} else {
				clf = ClassifierStatic
			}
		}
		return &MemberDef{
			Raw:        rawLine,
			Name:       m[1],
			Visibility: vis,
			Classifier: clf,
			IsMethod:   true,
			Params:     parseParams(m[2]),
			ReturnType: tildeToAngle(m[3]),
		}
	}

	// Field: "Type name [$]"
	m := reField.FindStringSubmatch(rest)
	if m != nil {
		if m[3] != "" && clf == ClassifierNone {
			clf = ClassifierStatic
		}
		return &MemberDef{
			Raw:        rawLine,
			Name:       m[2],
			Visibility: vis,
			Classifier: clf,
			IsMethod:   false,
			FieldType:  tildeToAngle(m[1]),
		}
	}

	// Fallback: bare name (no type annotation)
	return &MemberDef{Raw: rawLine, Name: rest, Visibility: vis, Classifier: clf}
}

// parseRelationTypes maps raw string tokens to typed enum values.
func parseRelationTypes(leftRaw, linkRaw, rightRaw string) (RelationType, LinkStyle, RelationType) {
	rtMap := map[string]RelationType{
		"<|": RelationInheritance,
		"*":  RelationComposition,
		"o":  RelationAggregation,
		">":  RelationAssociation,
		"<":  RelationAssociationL,
		"|>": RelationRealization,
		"":   RelationNone,
	}
	lsMap := map[string]LinkStyle{"--": LinkSolid, "..": LinkDashed}

	lt := rtMap[leftRaw]
	ls, ok := lsMap[linkRaw]
	if !ok {
		ls = LinkSolid
	}
	rt := rtMap[rightRaw]
	return lt, ls, rt
}

// ---------------------------------------------------------------------------
// Parser
// ---------------------------------------------------------------------------

// Parse processes a complete Mermaid classDiagram source string and returns
// a fully populated *ClassDiagram.  It never returns an error; unparseable
// lines are silently skipped so that partial diagrams still produce output.
func Parse(source string) *ClassDiagram {
	diagram := newClassDiagram()
	lines := strings.Split(source, "\n")
	idx := 0

	// ---- Strip YAML front-matter  (--- ... ---) ----
	if idx < len(lines) && reFMStart.MatchString(strings.TrimSpace(lines[idx])) {
		idx++
		for idx < len(lines) {
			l := strings.TrimSpace(lines[idx])
			if idx > 0 && reFMEnd.MatchString(l) {
				idx++
				break
			}
			if m := reFMTitle.FindStringSubmatch(l); m != nil {
				diagram.Title = strings.TrimSpace(m[1])
			}
			idx++
		}
	}

	// ---- Skip the "classDiagram" keyword line ----
	for idx < len(lines) {
		s := strings.TrimSpace(lines[idx])
		if s == "classDiagram" {
			idx++
			break
		}
		if s != "" {
			break // non-empty, non-keyword → start parsing immediately
		}
		idx++
	}

	// ---- Main parse loop ----
	var currentClass *ClassDef
	inClassBlock := false
	var currentNS string
	inNSBlock := false

	for idx < len(lines) {
		raw := lines[idx]
		line := strings.TrimSpace(raw)
		idx++

		// Skip blank lines and comments
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}

		// ---- Close a block ----
		if line == "}" {
			if inClassBlock {
				inClassBlock = false
				currentClass = nil
			} else if inNSBlock {
				inNSBlock = false
				currentNS = ""
			}
			continue
		}

		// ---- direction ----
		if m := reDirection.FindStringSubmatch(line); m != nil {
			diagram.Direction = Direction(strings.ToUpper(m[1]))
			continue
		}

		// ---- notes ----
		if m := reNoteFor.FindStringSubmatch(line); m != nil {
			cls := diagram.getOrCreateClass(m[1])
			cls.Notes = append(cls.Notes, m[2])
			diagram.Notes = append(diagram.Notes, Note{Text: m[2], ClassName: m[1]})
			continue
		}
		if m := reNote.FindStringSubmatch(line); m != nil {
			diagram.Notes = append(diagram.Notes, Note{Text: m[1]})
			continue
		}

		// ---- interactions ----
		if m := reClickHref.FindStringSubmatch(line); m != nil {
			diagram.Interactions = append(diagram.Interactions, Interaction{
				ClassName: m[1], Action: "link", Reference: m[2], Tooltip: m[3],
			})
			continue
		}
		if m := reClickCall.FindStringSubmatch(line); m != nil {
			diagram.Interactions = append(diagram.Interactions, Interaction{
				ClassName: m[1], Action: "callback", Reference: m[2], Tooltip: m[3],
			})
			continue
		}

		// ---- styling ----
		if m := reClassDef.FindStringSubmatch(line); m != nil {
			diagram.ClassDefStyles[m[1]] = &ClassDefStyle{Name: m[1], Style: strings.TrimSpace(m[2])}
			continue
		}
		if m := reCSSClass.FindStringSubmatch(line); m != nil {
			names := splitAndTrim(m[1], ",")
			diagram.CSSClassAssignments = append(diagram.CSSClassAssignments,
				CSSClassAssignment{ClassNames: names, CSSClass: m[2]})
			for _, n := range names {
				cls := diagram.getOrCreateClass(n)
				cls.CSSClasses = appendUnique(cls.CSSClasses, m[2])
			}
			continue
		}
		if m := reStyle.FindStringSubmatch(line); m != nil {
			diagram.getOrCreateClass(m[1]).Style = strings.TrimSpace(m[2])
			continue
		}

		// ---- namespace opener ----
		if m := reNSStart.FindStringSubmatch(line); m != nil {
			nsName := m[1]
			if _, ok := diagram.Namespaces[nsName]; !ok {
				diagram.Namespaces[nsName] = &Namespace{Name: nsName}
			}
			currentNS = nsName
			inNSBlock = true
			continue
		}

		// ---- external annotation:  <<Interface>> ClassName ----
		if m := reAnnotExt.FindStringSubmatch(line); m != nil {
			cls := diagram.getOrCreateClass(m[2])
			cls.Annotation = parseAnnotation(m[1])
			continue
		}

		// ---- lollipop interfaces ----
		if m := reLollipopL.FindStringSubmatch(line); m != nil {
			diagram.Lollipops = append(diagram.Lollipops,
				LollipopInterface{InterfaceName: m[1], ClassName: m[2]})
			diagram.getOrCreateClass(m[1])
			diagram.getOrCreateClass(m[2])
			continue
		}
		if m := reLollipopR.FindStringSubmatch(line); m != nil {
			diagram.Lollipops = append(diagram.Lollipops,
				LollipopInterface{InterfaceName: m[2], ClassName: m[1]})
			diagram.getOrCreateClass(m[1])
			diagram.getOrCreateClass(m[2])
			continue
		}

		// ---- relation ----
		if m := reRelation.FindStringSubmatch(line); m != nil {
			// m: 1=classA 2=card1 3=ltype 4=link 5=rtype 6=card2 7=classB 8=label
			lt, ls, rt := parseRelationTypes(m[3], m[4], m[5])
			rel := Relation{
				Left:      RelationEnd{ClassName: m[1], RelationType: lt, Cardinality: m[2]},
				Right:     RelationEnd{ClassName: m[7], RelationType: rt, Cardinality: m[6]},
				LinkStyle: ls,
				Label:     strings.TrimSpace(m[8]),
			}
			diagram.Relations = append(diagram.Relations, rel)
			diagram.getOrCreateClass(m[1])
			diagram.getOrCreateClass(m[7])
			continue
		}

		// ---- standalone CSS shorthand:  Foo:::myStyle ----
		if m := reCSSInline.FindStringSubmatch(line); m != nil {
			cls := diagram.getOrCreateClass(m[1])
			cls.CSSClasses = appendUnique(cls.CSSClasses, m[2])
			continue
		}

		// ---- class declaration ----
		if m := reClassDecl.FindStringSubmatch(line); m != nil {
			// m: 1=name 2=generic 3=label 4=:::css 5=cssName 6={
			name := m[1]
			label := m[3]
			cssName := m[5]
			hasBrace := m[6] == "{"
			cls := diagram.getOrCreateClass(name)
			if label != "" {
				cls.Label = label
			}
			if cssName != "" {
				cls.CSSClasses = appendUnique(cls.CSSClasses, cssName)
			}
			if currentNS != "" {
				cls.Namespace = currentNS
				ns := diagram.Namespaces[currentNS]
				ns.Classes = appendUnique(ns.Classes, name)
			}
			currentClass = cls
			inClassBlock = hasBrace
			continue
		}

		// ---- colon-style member (outside block):  ClassName : +String name ----
		if !inClassBlock {
			if m := reColonMember.FindStringSubmatch(line); m != nil {
				targetName := m[1]
				memberRaw := strings.TrimSpace(m[2])
				cls := diagram.getOrCreateClass(targetName)
				// Annotation via colon:  Animal : <<Abstract>>
				if sa := reStereotype.FindStringSubmatch(memberRaw); sa != nil {
					cls.Annotation = parseAnnotation(sa[1])
				} else {
					addMember(cls, memberRaw)
				}
				continue
			}
		}

		// ---- inside a class block ----
		if inClassBlock && currentClass != nil {
			// Stereotype annotation
			if m := reStereotype.FindStringSubmatch(line); m != nil {
				currentClass.Annotation = parseAnnotation(m[1])
				continue
			}
			// Enum values (only after <<Enumeration>> is set, or standalone uppercase ident)
			if currentClass.IsEnum() {
				if m := reEnumValue.FindStringSubmatch(line); m != nil {
					currentClass.EnumValues = append(currentClass.EnumValues,
						EnumValue{Name: m[1], ExplicitValue: m[2]})
					continue
				}
			}
			// Regular member
			addMember(currentClass, line)
		}
	}

	return diagram
}

// addMember parses a raw member line and appends it to the class.
func addMember(cls *ClassDef, line string) {
	if member := parseMemberLine(line); member != nil {
		cls.Members = append(cls.Members, *member)
	}
}

// ---------------------------------------------------------------------------
// Small utilities
// ---------------------------------------------------------------------------

// splitAndTrim splits s by sep and trims whitespace from each piece.
func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// appendUnique appends v to slice only when not already present.
func appendUnique(slice []string, v string) []string {
	for _, s := range slice {
		if s == v {
			return slice
		}
	}
	return append(slice, v)
}
