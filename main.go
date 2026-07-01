package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "schemainfer:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("schemainfer", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("out", "", "write schema to a file")
	title := fs.String("title", "", "schema title")

	var flags []string
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && (arg == "-out" || arg == "--out" || arg == "-title" || arg == "--title") && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	if err := fs.Parse(flags); err != nil {
		return err
	}
	if len(positional) != 1 {
		return fmt.Errorf("usage: schemainfer samples.jsonl [--out schema.json]")
	}
	records, err := readRecordsFile(positional[0])
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fmt.Errorf("no JSON records found")
	}
	root := inferRecords(records)
	schema := finalize(root)
	schema.Schema = "https://json-schema.org/draft/2020-12/schema"
	if *title != "" {
		schema.Title = *title
	}
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if *out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}
