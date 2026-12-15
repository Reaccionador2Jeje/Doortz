package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExpressionsAndVariables(t *testing.T) {
	src := "let base = 40 + 2\nlet message = \"answer: \" + base\nprint message\nprint (base * 2)\n"
	var out bytes.Buffer
	if err := runWithOutput(src, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "answer: 42\n84\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestDoorExample(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "door.dor"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runWithOutput(string(data), &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "event: door.opened\nopen\nevent: door.closed\nclosed\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestDivisionByZero(t *testing.T) {
	_, err := eval([]string{"8", "/", "0"}, map[string]value{}, map[string]*instance{})
	if err == nil {
		t.Fatal("expected division-by-zero error")
	}
}

func TestEntitiesHaveIndependentState(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "entities.dor"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runWithOutput(string(data), &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "event: door.opened\\nopen\\nclosed\\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
