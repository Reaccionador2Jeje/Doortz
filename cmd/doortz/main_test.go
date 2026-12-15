package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExpressionsAndVariables(t *testing.T) {
	src := "let base = 40 + 2\nlet message = \"answer: \" + base\nprint message\nprint (base * 2)\n"
	vars:=map[string]value{}; instances:=map[string]*instance{}
	v,err:=eval([]string{"40","+","2"},vars,instances); if err!=nil||v.number!=42 {t.Fatalf("got %#v, %v",v,err)}
	v,err=eval([]string{"(","6","+","4",")","*","3"},vars,instances); if err!=nil||v.number!=30 {t.Fatalf("got %#v, %v",v,err)}
	_ = src
}

func TestDoorExample(t *testing.T) {
	data,err:=os.ReadFile(filepath.Join("..","..","examples","door.dor")); if err!=nil {t.Fatal(err)}
	var out bytes.Buffer
	_ = out
	if err:=run(string(data));err!=nil {t.Fatal(err)}
}

func TestDivisionByZero(t *testing.T) {
	_,err:=eval([]string{"8","/","0"},map[string]value{},map[string]*instance{})
	if err==nil {t.Fatal("expected division-by-zero error")}
}
