package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type Schema struct {
	Schema     string             `json:"$schema,omitempty"`
	Title      string             `json:"title,omitempty"`
	Type       any                `json:"type,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Required   []string           `json:"required,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
}

type node struct {
	schema  *Schema
	samples int
	present map[string]int
	props   map[string]*node
	items   *node
}

func inferRecords(records []any) *node {
	var root *node
	for _, record := range records {
		current := inferValue(record)
		if root == nil {
			root = current
		} else {
			root = mergeNodes(root, current)
		}
	}
	return root
}

func inferValue(v any) *node {
	n := &node{samples: 1, present: map[string]int{}, props: map[string]*node{}}
	switch x := v.(type) {
	case nil:
		n.schema = &Schema{Type: "null"}
	case bool:
		n.schema = &Schema{Type: "boolean"}
	case string:
		n.schema = &Schema{Type: "string"}
	case json.Number:
		n.schema = &Schema{Type: numberType(x)}
	case []any:
		n.schema = &Schema{Type: "array"}
		for _, item := range x {
			child := inferValue(item)
			if n.items == nil {
				n.items = child
			} else {
				n.items = mergeNodes(n.items, child)
			}
		}
	case map[string]any:
		n.schema = &Schema{Type: "object"}
		for key, value := range x {
			child := inferValue(value)
			if old, ok := n.props[key]; ok {
				n.props[key] = mergeNodes(old, child)
			} else {
				n.props[key] = child
			}
			n.present[key]++
		}
	default:
		n.schema = &Schema{Type: "unknown"}
	}
	return n
}

func numberType(n json.Number) string {
	if strings.ContainsAny(n.String(), ".eE") {
		return "number"
	}
	return "integer"
}

func mergeNodes(a, b *node) *node {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	out := &node{
		samples: a.samples + b.samples,
		present: map[string]int{},
		props:   map[string]*node{},
	}
	out.schema = mergeSchemas(a.schema, b.schema)
	for key, count := range a.present {
		out.present[key] += count
	}
	for key, count := range b.present {
		out.present[key] += count
	}
	for key, child := range a.props {
		out.props[key] = child
	}
	for key, child := range b.props {
		if old, ok := out.props[key]; ok {
			out.props[key] = mergeNodes(old, child)
		} else {
			out.props[key] = child
		}
	}
	out.items = mergeNodes(a.items, b.items)
	return out
}

func mergeSchemas(a, b *Schema) *Schema {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	out := &Schema{Schema: a.Schema, Title: a.Title}
	if out.Schema == "" {
		out.Schema = b.Schema
	}
	if out.Title == "" {
		out.Title = b.Title
	}
	types := mergeTypes(typeList(a.Type), typeList(b.Type))
	switch len(types) {
	case 0:
		out.Type = nil
	case 1:
		out.Type = types[0]
	default:
		out.Type = types
	}
	return out
}

func typeList(t any) []string {
	switch v := t.(type) {
	case string:
		if v == "" {
			return nil
		}
		return []string{v}
	case []string:
		return v
	case []any:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func mergeTypes(a, b []string) []string {
	seen := map[string]bool{}
	all := make([]string, 0, len(a)+len(b))
	all = append(all, a...)
	all = append(all, b...)
	for _, t := range all {
		if t != "" {
			seen[t] = true
		}
	}
	if seen["number"] {
		delete(seen, "integer")
	}
	order := []string{"null", "boolean", "integer", "number", "string", "array", "object", "unknown"}
	var out []string
	for _, t := range order {
		if seen[t] {
			out = append(out, t)
			delete(seen, t)
		}
	}
	var rest []string
	for t := range seen {
		rest = append(rest, t)
	}
	sort.Strings(rest)
	return append(out, rest...)
}

func finalize(n *node) *Schema {
	if n == nil {
		return nil
	}
	if n.schema == nil {
		n.schema = &Schema{}
	}
	if typeContains(n.schema.Type, "object") {
		props := map[string]*Schema{}
		required := []string{}
		for key, child := range n.props {
			props[key] = finalize(child)
			if n.present[key] == n.samples {
				required = append(required, key)
			}
		}
		sort.Strings(required)
		n.schema.Properties = props
		n.schema.Required = required
	}
	if n.items != nil {
		n.schema.Items = finalize(n.items)
	}
	return n.schema
}

func typeContains(t any, want string) bool {
	for _, item := range typeList(t) {
		if item == want {
			return true
		}
	}
	return false
}

func readRecords(r io.Reader) ([]any, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var records []any
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		records = append(records, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func readRecordsFile(path string) ([]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readRecords(file)
}
