// Package mermaid provides a complete parser for Mermaid class diagrams.
// Covers every feature from https://mermaid.js.org/syntax/classDiagram.html
package mermaid

// ---------------------------------------------------------------------------
// Enums
// ---------------------------------------------------------------------------

// Visibility represents the UML visibility modifier of a class member.
type Visibility string

const (
	VisibilityPublic    Visibility = "+"
	VisibilityPrivate   Visibility = "-"
	VisibilityProtected Visibility = "#"
	VisibilityPackage   Visibility = "~"
	VisibilityUnknown   Visibility = ""
)

// Classifier represents an optional modifier at the end of a member declaration.
//
//	*  → Abstract
//	$  → Static
type Classifier string

const (
	ClassifierAbstract Classifier = "*"
	ClassifierStatic   Classifier = "$"
	ClassifierNone     Classifier = ""
)

// RelationType represents one end of a UML relation arrow.
type RelationType string

const (
	RelationInheritance  RelationType = "<|" // filled triangle  IS-A
	RelationComposition  RelationType = "*"  // filled diamond
	RelationAggregation  RelationType = "o"  // open diamond
	RelationAssociation  RelationType = ">"  // open arrow →
	RelationAssociationL RelationType = "<"  // open arrow ←
	RelationRealization  RelationType = "|>" // open triangle
	RelationNone         RelationType = ""   // plain link end
)

// LinkStyle is the line style between two related classes.
type LinkStyle string

const (
	LinkSolid  LinkStyle = "--"
	LinkDashed LinkStyle = ".."
)

// AnnotationType classifies a Mermaid stereotype annotation.
type AnnotationType string

const (
	AnnotationInterface   AnnotationType = "interface"
	AnnotationAbstract    AnnotationType = "abstract"
	AnnotationService     AnnotationType = "service"
	AnnotationEnumeration AnnotationType = "enumeration"
	AnnotationEnum        AnnotationType = "enum"
	AnnotationCustom      AnnotationType = "custom"
)

// Direction is the layout direction of the diagram.
type Direction string

const (
	DirectionTB Direction = "TB" // top → bottom (default)
	DirectionBT Direction = "BT"
	DirectionLR Direction = "LR"
	DirectionRL Direction = "RL"
)

// ---------------------------------------------------------------------------
// Member model
// ---------------------------------------------------------------------------

// EnumValue is a single constant inside an <<Enumeration>> class.
//
//	NORTH               → Name="NORTH", ExplicitValue=""
//	OK = 200            → Name="OK",    ExplicitValue="200"
type EnumValue struct {
	Name          string
	ExplicitValue string // empty when not provided
}

// ParamDef is one parameter in a method signature.
//
//	String name   → TypeHint="String", Name="name"
//	int           → TypeHint="int",    Name="" (anonymous)
type ParamDef struct {
	TypeHint string
	Name     string
}

// MemberDef represents one field OR one method inside a class.
//
//	+String name$           → field,  Public,    Static
//	-List<int> items        → field,  Private,   no classifier
//	+swim() bool*           → method, Public,    Abstract, returns bool
//	#compute(int x, String y) → method, Protected, 2 params
type MemberDef struct {
	Raw        string     // original source line (for debugging)
	Name       string
	Visibility Visibility
	Classifier Classifier
	IsMethod   bool

	// Field-only
	FieldType string // e.g. "String", "List<int>"

	// Method-only
	Params     []ParamDef
	ReturnType string // e.g. "bool", "List<String>"; empty = void
}

// ---------------------------------------------------------------------------
// Class model
// ---------------------------------------------------------------------------

// Annotation represents a Mermaid stereotype: <<Interface>>, <<Abstract>>, etc.
type Annotation struct {
	Kind  AnnotationType
	Value string // raw text inside << >>
}

// ClassDef is the full representation of one Mermaid class node.
//
//	class Foo["My Label"]:::myStyle { <<Interface>> ... }
type ClassDef struct {
	Name       string      // identifier used in relations
	Label      string      // display label – may differ from Name
	Annotation *Annotation // nil if no annotation
	Members    []MemberDef
	EnumValues []EnumValue
	Namespace  string   // enclosing namespace, empty if none
	CSSClasses []string // attached via ::: or cssClass
	Style      string   // inline style string, empty if none
	Notes      []string // note for ClassName "..."
}

// IsInterface returns true when the class carries an <<Interface>> annotation.
func (c *ClassDef) IsInterface() bool {
	return c.Annotation != nil && c.Annotation.Kind == AnnotationInterface
}

// IsAbstract returns true when the class carries an <<Abstract>> annotation.
func (c *ClassDef) IsAbstract() bool {
	return c.Annotation != nil && c.Annotation.Kind == AnnotationAbstract
}

// IsEnum returns true when the class carries an <<Enumeration>> or <<enum>> annotation.
func (c *ClassDef) IsEnum() bool {
	return c.Annotation != nil &&
		(c.Annotation.Kind == AnnotationEnumeration || c.Annotation.Kind == AnnotationEnum)
}

// ---------------------------------------------------------------------------
// Relation model
// ---------------------------------------------------------------------------

// RelationEnd is one endpoint of a UML relation.
type RelationEnd struct {
	ClassName    string
	RelationType RelationType
	Cardinality  string // e.g. "1", "0..*", "n"; empty if not specified
}

// Relation is a directed (or bidirectional) relationship between two classes.
//
//	ClassA "1" <|-- "0..*" ClassB : label
//	ClassA *--|> ClassB              ← two-way
type Relation struct {
	Left      RelationEnd
	Right     RelationEnd
	LinkStyle LinkStyle
	Label     string // empty if no label
}

// IsTwoWay returns true when both ends carry a non-empty RelationType.
func (r *Relation) IsTwoWay() bool {
	return r.Left.RelationType != RelationNone && r.Right.RelationType != RelationNone
}

// ---------------------------------------------------------------------------
// Lollipop interface
// ---------------------------------------------------------------------------

// LollipopInterface represents the lollipop notation.
//
//	bar ()-- foo   or   foo --() bar
//	→ InterfaceName="bar", ClassName="foo"
type LollipopInterface struct {
	InterfaceName string
	ClassName     string
}

// ---------------------------------------------------------------------------
// Namespace
// ---------------------------------------------------------------------------

// Namespace is a named group of classes.
type Namespace struct {
	Name    string
	Classes []string // class names inside this namespace
}

// ---------------------------------------------------------------------------
// Styling
// ---------------------------------------------------------------------------

// ClassDefStyle represents a named CSS style definition.
//
//	classDef utility fill:#f9f,stroke:#333;
type ClassDefStyle struct {
	Name  string
	Style string
}

// CSSClassAssignment attaches a CSS class to one or more class nodes.
//
//	cssClass "Foo,Bar" myStyle
type CSSClassAssignment struct {
	ClassNames []string
	CSSClass   string
}

// ---------------------------------------------------------------------------
// Interaction
// ---------------------------------------------------------------------------

// Interaction is a click/link event attached to a class node.
//
//	click ClassName href "url" "tooltip"
//	click ClassName call callbackFn() "tooltip"
//	link  ClassName "url" "tooltip"
type Interaction struct {
	ClassName string
	Action    string // "link" | "callback"
	Reference string // URL or callback function name
	Tooltip   string // empty if not specified
}

// ---------------------------------------------------------------------------
// Note
// ---------------------------------------------------------------------------

// Note is a diagram-level or class-level annotation.
//
//	note "global text"
//	note for Animal "class-specific text"
type Note struct {
	Text      string
	ClassName string // empty = global note
}

// ---------------------------------------------------------------------------
// Root diagram model
// ---------------------------------------------------------------------------

// ClassDiagram is the complete parsed representation of a Mermaid classDiagram.
// It is the top-level value returned by Parse().
type ClassDiagram struct {
	Title     string    // from YAML front-matter; empty if absent
	Direction Direction // default: DirectionTB

	Classes    map[string]*ClassDef    // keyed by class identifier
	Relations  []Relation
	Lollipops  []LollipopInterface
	Namespaces map[string]*Namespace   // keyed by namespace name

	Notes        []Note
	Interactions []Interaction

	ClassDefStyles      map[string]*ClassDefStyle // keyed by style name
	CSSClassAssignments []CSSClassAssignment
}

// newClassDiagram returns an initialised ClassDiagram with all maps and slices ready.
func newClassDiagram() *ClassDiagram {
	return &ClassDiagram{
		Direction:      DirectionTB,
		Classes:        make(map[string]*ClassDef),
		Namespaces:     make(map[string]*Namespace),
		ClassDefStyles: make(map[string]*ClassDefStyle),
	}
}

// getOrCreateClass returns the named class, creating an empty one if needed.
func (d *ClassDiagram) getOrCreateClass(name string) *ClassDef {
	if cls, ok := d.Classes[name]; ok {
		return cls
	}
	cls := &ClassDef{Name: name}
	d.Classes[name] = cls
	return cls
}
