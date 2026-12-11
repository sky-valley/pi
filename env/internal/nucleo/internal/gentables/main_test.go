package main

import (
	"bytes"
	"os"
	"regexp"
	"testing"
)

func TestTablesAreCurrent(t *testing.T) {
	nucleo, segmentation := registryCrate(nucleoCrate), registryCrate(segmentationCrate)
	if nucleo == "" || segmentation == "" {
		t.Skip("the crates are not in cargo's registry")
	}
	want, err := generate(nucleo, segmentation)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../tables.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("tables.go is not what the crates generate: run go generate in env/internal/nucleo")
	}
}

func TestTablesSayTheyAreGenerated(t *testing.T) {
	src, err := os.ReadFile("../../tables.go")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`).Match(src) {
		t.Error("tables.go lacks the generated-code comment")
	}
}
