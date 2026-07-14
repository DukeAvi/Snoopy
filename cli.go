package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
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
		fmt.Fprintln(stdout, "Usage: snoopy [build] [flags]\n       snoopy init <directory>\n       snoopy serve [flags]\nRun snoopy build -help for options.")
		return nil
	case "init":
		flags := flag.NewFlagSet("init", flag.ContinueOnError)
		flags.SetOutput(stderr)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("usage: snoopy init <directory>")
		}
		if err := initSite(flags.Arg(0)); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Created %s. Next: snoopy build -root %s\n", flags.Arg(0), flags.Arg(0))
		return nil
	case "build", "serve":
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
	if command == "serve" {
		return serve(opts, stdout)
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
	flags.StringVar(&opts.AssetsDir, "assets", opts.AssetsDir, "static files, copied to output/assets")
	flags.StringVar(&opts.Addr, "addr", opts.Addr, "preview listen address (serve only)")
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
	opts.AssetsDir = sitePath(*root, opts.AssetsDir)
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
	output, err := resolvedPath(opts.OutputDir)
	if err != nil {
		return err
	}
	for _, source := range []string{opts.ContentDir, opts.TemplatePath, opts.ConfigPath, opts.AssetsDir} {
		if source == "" {
			continue
		}
		path, err := resolvedPath(source)
		if err != nil {
			return err
		}
		if inside(output, path) || inside(path, output) {
			return fmt.Errorf("output directory must be separate from source files")
		}
	}
	return nil
}

// Follow existing parents too, so a symlink cannot sneak output into content.
func resolvedPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	parent, err := resolvedPath(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(abs)), nil
}

func inside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(rel)
}
