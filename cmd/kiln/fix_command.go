// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/usekiln/kiln/pkg/fixer"
	"github.com/usekiln/kiln/pkg/scanner"
)

// handleFix processes the 'fix' command
func handleFix(args []string) {
	// Parse flags
	opts := fixer.FixOptions{
		Interactive: false,
		DryRun:      false,
		Backup:      true,
	}

	var paths []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch arg {
		case "--interactive", "-i":
			opts.Interactive = true
		case "--dry-run":
			opts.DryRun = true
		case "--no-backup":
			opts.Backup = false
		case "--help", "-h":
			printFixHelp()
			return
		default:
			if !strings.HasPrefix(arg, "-") {
				paths = append(paths, arg)
			} else {
				fmt.Printf("❌ Unknown flag: %s\n", arg)
				printFixHelp()
				os.Exit(1)
			}
		}
	}

	if len(paths) == 0 {
		fmt.Println("❌ Error: no path specified")
		fmt.Println()
		printFixHelp()
		os.Exit(1)
	}

	// For now, only support single file
	path := paths[0]

	// Initialize scanner
	s, err := scanner.New(nil)
	if err != nil {
		fmt.Printf("❌ Error initializing scanner: %v\n", err)
		os.Exit(1)
	}

	// Initialize fixer
	f, err := fixer.New(s)
	if err != nil {
		fmt.Printf("❌ Error initializing fixer: %v\n", err)
		os.Exit(1)
	}

	// Print header
	printFixHeader(path, opts)

	// Run fix
	result, err := f.Fix(path, opts)
	if err != nil {
		fmt.Printf("❌ Fix failed: %v\n", err)
		os.Exit(1)
	}

	// Exit with appropriate code
	if result.Failed > 0 {
		os.Exit(1)
	}
}

func printFixHeader(path string, opts fixer.FixOptions) {
	bold := "\033[1m"
	cyan := "\033[36m"
	reset := "\033[0m"

	fmt.Print(bold)
	fmt.Print("🔥 ")
	fmt.Print(cyan)
	fmt.Print("Kiln Auto-Fix")
	fmt.Print(reset)
	fmt.Println()
	fmt.Println()

	fmt.Printf("Target: %s\n", path)

	if opts.DryRun {
		fmt.Println("Mode: Dry Run (no changes will be made)")
	} else if opts.Interactive {
		fmt.Println("Mode: Interactive (will prompt for each fix)")
	} else {
		fmt.Println("Mode: Automatic")
	}

	if opts.Backup && !opts.DryRun {
		fmt.Println("Backup: Enabled")
	}

	fmt.Println()
}

func printFixHelp() {
	fmt.Println("USAGE:")
	fmt.Println("  kiln fix <path> [options]")
	fmt.Println()
	fmt.Println("DESCRIPTION:")
	fmt.Println("  Automatically fix SOC2 compliance findings in Terraform files.")
	fmt.Println("  Creates backup files before making changes.")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -i, --interactive   Prompt before applying each fix")
	fmt.Println("  --dry-run           Show what would be fixed without applying")
	fmt.Println("  --no-backup         Don't create backup files")
	fmt.Println("  -h, --help          Show this help message")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Fix all findings automatically")
	fmt.Println("  kiln fix main.tf")
	fmt.Println()
	fmt.Println("  # Preview changes first")
	fmt.Println("  kiln fix main.tf --dry-run")
	fmt.Println()
	fmt.Println("  # Confirm each fix interactively")
	fmt.Println("  kiln fix main.tf --interactive")
	fmt.Println()
	fmt.Println("SAFETY:")
	fmt.Println("  - Backup files (.backup) are created automatically")
	fmt.Println("  - Run 'terraform plan' after fixing to review changes")
	fmt.Println("  - Use 'terraform fmt' to format the fixed code")
	fmt.Println()
}
