// Command routes-maker generates github.com/go-telegram/bot handler files from
// a routesmaker YAML configuration.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	routesmaker "telegram-go-router-maker"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, stderr io.Writer) error {
	fs := flag.NewFlagSet("routes-maker", flag.ContinueOnError)
	fs.SetOutput(stderr)

	configPath := fs.String("config", "demo.yml", "path to YAML configuration")
	outputDir := fs.String("out", "", "override project.output_dir")
	checkOnly := fs.Bool("check", false, "validate configuration and generated formatting without writing files")
	dryRun := fs.Bool("dry-run", false, "print generated file paths without writing files")
	printSource := fs.Bool("stdout", false, "print generated source files to stdout instead of writing files")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := routesmaker.LoadFile(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if *outputDir != "" {
		cfg.Project.OutputDir = *outputDir
	}

	files, err := routesmaker.Generate(cfg)
	if err != nil {
		return fmt.Errorf("generate files: %w", err)
	}

	switch {
	case *checkOnly:
		_, err = fmt.Fprintf(stdout, "ok: %s generates %d files\n", *configPath, len(files))
		return err
	case *dryRun:
		for _, file := range files {
			if _, err := fmt.Fprintln(stdout, filepath.Clean(file.Path)); err != nil {
				return err
			}
		}
		return nil
	case *printSource:
		for i, file := range files {
			if i > 0 {
				if _, err := fmt.Fprintln(stdout); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(stdout, "===== %s =====\n%s", filepath.Clean(file.Path), file.Content); err != nil {
				return err
			}
		}
		return nil
	default:
		if err := routesmaker.WriteFiles(files); err != nil {
			return fmt.Errorf("write files: %w", err)
		}
		_, err = fmt.Fprintf(stdout, "wrote %d files to %s\n", len(files), cfg.Project.OutputDir)
		return err
	}
}
