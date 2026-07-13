package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequiredFields(t *testing.T) {
	records, err := readRecords(strings.NewReader("{\"id\":1,\"name\":\"a\"}\n{\"id\":2}\n"))
	if err != nil {
		t.Fatal(err)
	}
	schema := finalize(inferRecords(records))
	if schema.Type != "object" {
		t.Fatalf("root type = %v", schema.Type)
	}
	if schema.Properties["id"].Type != "integer" {
		t.Fatalf("id type = %v", schema.Properties["id"].Type)
	}
	if len(schema.Required) != 1 || schema.Required[0] != "id" {
		t.Fatalf("required = %v", schema.Required)
	}
}

func TestNumberMerge(t *testing.T) {
	records, err := readRecords(strings.NewReader("{\"n\":1}\n{\"n\":1.5}\n"))
	if err != nil {
		t.Fatal(err)
	}
	schema := finalize(inferRecords(records))
	if schema.Properties["n"].Type != "number" {
		t.Fatalf("n type = %v", schema.Properties["n"].Type)
	}
}

func TestArrayItems(t *testing.T) {
	records, err := readRecords(strings.NewReader("{\"tags\":[\"a\"]}\n{\"tags\":[\"b\",\"c\"]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	schema := finalize(inferRecords(records))
	tags := schema.Properties["tags"]
	if tags.Type != "array" || tags.Items == nil || tags.Items.Type != "string" {
		t.Fatalf("tags schema = %#v", tags)
	}
}

func TestRunWritesOutput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "samples.jsonl")
	output := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(input, []byte("{\"id\":1}\n{\"id\":2}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{input, "--out", output, "--title", "Fixtures"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var schema Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	if schema.Title != "Fixtures" {
		t.Fatalf("title = %q", schema.Title)
	}
	if schema.Type != "object" {
		t.Fatalf("type = %v", schema.Type)
	}
}
