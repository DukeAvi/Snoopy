package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) error {
	command := "build"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}
	switch command {
	case "help":
		fmt.Fprintln(stdout, "Usage: snoopy [build] [flags]\nRun snoopy build -help for options.")
		return nil
	case "build":
	default:
		return fmt.Errorf("unknown command %q; try snoopy help", command)
	}
	opts, err := parseBuildOptions(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := build(opts); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Built site in %s\n", opts.OutputDir)
	return nil
}

func parseBuildOptions(args []string, stderr io.Writer) (buildOptions, error) {
	opts := defaultOptions()
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "site directory")
	flags.StringVar(&opts.ContentDir, "content", opts.ContentDir, "Markdown directory, relative to root")
	flags.StringVar(&opts.TemplatePath, "template", opts.TemplatePath, "HTML template, relative to root")
	flags.StringVar(&opts.OutputDir, "output", opts.OutputDir, "output directory, relative to root")
	flags.StringVar(&opts.ConfigPath, "config", opts.ConfigPath, "site JSON, relative to root (optional by default)")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	opts.ContentDir = sitePath(*root, opts.ContentDir)
	opts.TemplatePath = sitePath(*root, opts.TemplatePath)
	opts.OutputDir = sitePath(*root, opts.OutputDir)
	opts.ConfigPath = sitePath(*root, opts.ConfigPath)
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			opts.RequireConfig = true
		}
	})
	return opts, validatePaths(opts)
}

func sitePath(root, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(root, path)
}

func validatePaths(opts buildOptions) error {
	for _, source := range []string{opts.ContentDir, opts.TemplatePath, opts.ConfigPath} {
		if source == "" {
			continue
		}
		if pathsOverlap(opts.OutputDir, source) {
			return fmt.Errorf("output directory must be separate from source files")
		}
	}
	return nil
}

func pathsOverlap(a, b string) bool {
	a, _ = filepath.Abs(a)
	b, _ = filepath.Abs(b)
	return inside(a, b) || inside(b, a)
}

func inside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(rel)
}
