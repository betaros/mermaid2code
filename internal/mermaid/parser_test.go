package mermaid_test

import (
	"testing"

	mermaid "github.com/betaros/mermaid_parser/internal/mermaid"
)

const fullDiagram = `
---
title: Full Feature Test
---
classDiagram
    direction LR

    namespace Transport {
        class Vehicle["Base Vehicle"] {
            <<Abstract>>
            +String make
            +String model
            -int year$
            +start() bool*
            +stop()
            +getInfo() String$
        }
        class Car {
            +int doors
            +drive(String destination) bool
        }
    }

    namespace Animals {
        class Animal {
            +String name
            +int age
        }
        class Duck {
            +String beakColor
            +swim()
            +quack()
        }
    }

    class Flyable {
        <<Interface>>
        +fly(int altitude) bool
        +land()
    }

    class HttpStatus {
        <<Enumeration>>
        OK = 200
        NOT_FOUND = 404
        SERVER_ERROR = 500
    }

    class Direction {
        <<enumeration>>
        NORTH
        SOUTH
        EAST
        WEST
    }

    class Logger["Application Logger"]:::utility {
        -List~String~ logs
        +log(String msg)
        +getLogs() List~String~
        +clear()$
    }

    %% Inheritance
    Vehicle <|-- Car
    Animal <|-- Duck

    %% Realization
    Flyable <|.. Duck

    %% Composition with label
    Car *-- HttpStatus : has status

    %% Association with cardinality
    Animal "1" --> "0..*" Duck : owns

    %% Two-way
    Duck <|--|> Animal

    %% Lollipop
    Flyable ()-- Duck

    %% Colon-style
    Animal : +String species
    Animal : +breathe()

    %% External annotation
    <<Service>> Logger

    %% Notes
    note "Global note"
    note for Animal "Animal note"

    %% Interactions
    click Duck href "https://example.com" "Duck page"
    click Logger call logCB() "Logger CB"

    %% Styling
    classDef utility fill:#f0f,stroke:#333
    cssClass "HttpStatus,Direction" enumStyle
    style Car fill:#bbf,stroke:#00f

    Car:::abstract
`

func TestParse_Title(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if d.Title != "Full Feature Test" {
		t.Errorf("title: got %q, want %q", d.Title, "Full Feature Test")
	}
}

func TestParse_Direction(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if d.Direction != mermaid.DirectionLR {
		t.Errorf("direction: got %q, want LR", d.Direction)
	}
}

func TestParse_Namespaces(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if _, ok := d.Namespaces["Transport"]; !ok {
		t.Error("missing namespace Transport")
	}
	if _, ok := d.Namespaces["Animals"]; !ok {
		t.Error("missing namespace Animals")
	}
	ns := d.Namespaces["Transport"]
	if !contains(ns.Classes, "Vehicle") || !contains(ns.Classes, "Car") {
		t.Errorf("Transport classes: got %v", ns.Classes)
	}
}

func TestParse_ClassLabel(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	v, ok := d.Classes["Vehicle"]
	if !ok {
		t.Fatal("Vehicle class missing")
	}
	if v.Label != "Base Vehicle" {
		t.Errorf("label: got %q, want %q", v.Label, "Base Vehicle")
	}
}

func TestParse_Annotation_Abstract(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	v := d.Classes["Vehicle"]
	if v.Annotation == nil {
		t.Fatal("Vehicle annotation is nil")
	}
	if v.Annotation.Kind != mermaid.AnnotationAbstract {
		t.Errorf("annotation kind: got %q, want abstract", v.Annotation.Kind)
	}
}

func TestParse_Annotation_Interface(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	f := d.Classes["Flyable"]
	if f == nil || f.Annotation == nil || f.Annotation.Kind != mermaid.AnnotationInterface {
		t.Error("Flyable should be <<Interface>>")
	}
	if !f.IsInterface() {
		t.Error("IsInterface() should be true for Flyable")
	}
}

func TestParse_Annotation_External(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	l := d.Classes["Logger"]
	if l == nil || l.Annotation == nil || l.Annotation.Kind != mermaid.AnnotationService {
		t.Error("Logger should have <<Service>> annotation via external notation")
	}
}

func TestParse_Fields(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	v := d.Classes["Vehicle"]
	fieldMap := memberMap(v.Members, false)
	if fieldMap["make"].FieldType != "String" {
		t.Errorf("Vehicle.make type: got %q", fieldMap["make"].FieldType)
	}
	if fieldMap["make"].Visibility != mermaid.VisibilityPublic {
		t.Errorf("Vehicle.make visibility: got %q", fieldMap["make"].Visibility)
	}
	if fieldMap["year"].Visibility != mermaid.VisibilityPrivate {
		t.Errorf("Vehicle.year visibility: got %q", fieldMap["year"].Visibility)
	}
	if fieldMap["year"].Classifier != mermaid.ClassifierStatic {
		t.Errorf("Vehicle.year classifier: got %q", fieldMap["year"].Classifier)
	}
}

func TestParse_Methods(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	v := d.Classes["Vehicle"]
	mthMap := memberMap(v.Members, true)
	start := mthMap["start"]
	if start == nil {
		t.Fatal("Vehicle.start() not found")
	}
	if start.ReturnType != "bool" {
		t.Errorf("start() return: got %q, want bool", start.ReturnType)
	}
	if start.Classifier != mermaid.ClassifierAbstract {
		t.Errorf("start() classifier: got %q, want *", start.Classifier)
	}
	getInfo := mthMap["getInfo"]
	if getInfo == nil {
		t.Fatal("Vehicle.getInfo() not found")
	}
	if getInfo.Classifier != mermaid.ClassifierStatic {
		t.Errorf("getInfo() classifier: got %q, want $", getInfo.Classifier)
	}
}

func TestParse_MethodParams(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	car := d.Classes["Car"]
	mthMap := memberMap(car.Members, true)
	drive := mthMap["drive"]
	if drive == nil {
		t.Fatal("Car.drive() not found")
	}
	if len(drive.Params) != 1 {
		t.Fatalf("drive() params: got %d, want 1", len(drive.Params))
	}
	if drive.Params[0].TypeHint != "String" || drive.Params[0].Name != "destination" {
		t.Errorf("drive() param: got %+v", drive.Params[0])
	}
	if drive.ReturnType != "bool" {
		t.Errorf("drive() return: got %q, want bool", drive.ReturnType)
	}
}

func TestParse_GenericType(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	l := d.Classes["Logger"]
	fieldMap := memberMap(l.Members, false)
	logs := fieldMap["logs"]
	if logs == nil {
		t.Fatal("Logger.logs not found")
	}
	if logs.FieldType != "List<String>" {
		t.Errorf("logs type: got %q, want List<String>", logs.FieldType)
	}
}

func TestParse_Enumeration(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	hs := d.Classes["HttpStatus"]
	if hs == nil {
		t.Fatal("HttpStatus missing")
	}
	if !hs.IsEnum() {
		t.Error("HttpStatus should be IsEnum()")
	}
	if len(hs.EnumValues) != 3 {
		t.Fatalf("HttpStatus enum values: got %d, want 3", len(hs.EnumValues))
	}
	if hs.EnumValues[0].Name != "OK" || hs.EnumValues[0].ExplicitValue != "200" {
		t.Errorf("first enum value: got %+v", hs.EnumValues[0])
	}
}

func TestParse_EnumWithoutValue(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	dir := d.Classes["Direction"]
	if dir == nil || !dir.IsEnum() {
		t.Fatal("Direction should be enum")
	}
	if len(dir.EnumValues) != 4 {
		t.Fatalf("Direction enum values: got %d, want 4", len(dir.EnumValues))
	}
	if dir.EnumValues[0].ExplicitValue != "" {
		t.Errorf("NORTH should have no explicit value")
	}
}

func TestParse_Relations_Inheritance(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	found := false
	for _, r := range d.Relations {
		if r.Left.ClassName == "Car" && r.Right.ClassName == "Vehicle" &&
			r.Left.RelationType == mermaid.RelationNone &&
			r.Right.RelationType == mermaid.RelationInheritance {
			found = true
		}
	}
	if !found {
		t.Error("expected Vehicle <|-- Car inheritance relation")
	}
}

func TestParse_Relations_Cardinality(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	for _, r := range d.Relations {
		if r.Left.ClassName == "Animal" && r.Right.ClassName == "Duck" {
			if r.Left.Cardinality != "1" {
				t.Errorf("Animal cardinality: got %q, want 1", r.Left.Cardinality)
			}
			if r.Right.Cardinality != "0..*" {
				t.Errorf("Duck cardinality: got %q, want 0..*", r.Right.Cardinality)
			}
			if r.Label != "owns" {
				t.Errorf("relation label: got %q, want owns", r.Label)
			}
			return
		}
	}
	t.Error("Animal --> Duck relation not found")
}

func TestParse_Relations_TwoWay(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	for _, r := range d.Relations {
		if r.Left.ClassName == "Duck" && r.Right.ClassName == "Animal" {
			if r.IsTwoWay() {
				return
			}
		}
	}
	t.Error("expected two-way Duck <|--|> Animal relation")
}

func TestParse_Lollipop(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if len(d.Lollipops) == 0 {
		t.Fatal("no lollipop interfaces found")
	}
	lo := d.Lollipops[0]
	if lo.InterfaceName != "Flyable" || lo.ClassName != "Duck" {
		t.Errorf("lollipop: got %+v", lo)
	}
}

func TestParse_ColonStyleMember(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	animal := d.Classes["Animal"]
	fieldMap := memberMap(animal.Members, false)
	if _, ok := fieldMap["species"]; !ok {
		t.Error("Animal.species (colon-style) not found")
	}
}

func TestParse_Notes(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if len(d.Notes) < 2 {
		t.Fatalf("notes: got %d, want ≥2", len(d.Notes))
	}
	var foundGlobal, foundAnimal bool
	for _, n := range d.Notes {
		if n.ClassName == "" && n.Text == "Global note" {
			foundGlobal = true
		}
		if n.ClassName == "Animal" && n.Text == "Animal note" {
			foundAnimal = true
		}
	}
	if !foundGlobal {
		t.Error("global note not found")
	}
	if !foundAnimal {
		t.Error("note for Animal not found")
	}
}

func TestParse_Interactions(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if len(d.Interactions) < 2 {
		t.Fatalf("interactions: got %d, want ≥2", len(d.Interactions))
	}
	var foundLink, foundCB bool
	for _, ia := range d.Interactions {
		if ia.ClassName == "Duck" && ia.Action == "link" {
			foundLink = true
		}
		if ia.ClassName == "Logger" && ia.Action == "callback" {
			foundCB = true
		}
	}
	if !foundLink {
		t.Error("Duck href interaction not found")
	}
	if !foundCB {
		t.Error("Logger callback interaction not found")
	}
}

func TestParse_Styling(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	if _, ok := d.ClassDefStyles["utility"]; !ok {
		t.Error("classDef utility not found")
	}
	if len(d.CSSClassAssignments) == 0 {
		t.Error("cssClass assignments missing")
	}
	car := d.Classes["Car"]
	if car.Style == "" {
		t.Error("Car inline style missing")
	}
	// Car:::abstract (standalone line)
	if !contains(car.CSSClasses, "abstract") {
		t.Errorf("Car CSS classes: got %v", car.CSSClasses)
	}
}

func TestParse_CSSInlineOnClassLine(t *testing.T) {
	d := mermaid.Parse(fullDiagram)
	logger := d.Classes["Logger"]
	if !contains(logger.CSSClasses, "utility") {
		t.Errorf("Logger CSS classes: got %v, want utility", logger.CSSClasses)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func memberMap(members []mermaid.MemberDef, methods bool) map[string]*mermaid.MemberDef {
	m := make(map[string]*mermaid.MemberDef)
	for i := range members {
		if members[i].IsMethod == methods {
			cp := members[i]
			m[cp.Name] = &cp
		}
	}
	return m
}
