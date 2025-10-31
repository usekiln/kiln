// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package fixer

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/usekiln/kiln/pkg/scanner"
)

// Fixer orchestrates the fix process
type Fixer struct {
	scanner   *scanner.Scanner
	generator *FixGenerator
	writer    *FileWriter
}

// New creates a new fixer
func New(s *scanner.Scanner) (*Fixer, error) {
	return &Fixer{
		scanner:   s,
		generator: NewFixGenerator(),
		writer:    NewFileWriter(),
	}, nil
}

// Fix scans and fixes a file
func (f *Fixer) Fix(path string, opts FixOptions) (*FixResult, error) {
	result := &FixResult{
		Fixes:  []Fix{},
		Errors: []string{},
	}

	// Step 1: Scan for violations
	fmt.Println("🔍 Scanning for violations...")
	scanResult, err := f.scanner.ScanPath(path)
	if err != nil {
		return nil, fmt.Errorf("scan failed: %w", err)
	}

	if len(scanResult.Violations) == 0 {
		fmt.Println("✅ No violations found!")
		return result, nil
	}

	fmt.Printf("Found %d violation(s) to fix\n\n", len(scanResult.Violations))

	// Step 2: Generate fixes
	var fixes []Fix
	for _, violation := range scanResult.Violations {
		fix, err := f.generator.Generate(violation)
		if err != nil {
			// Skip violations we can't fix
			continue
		}
		fixes = append(fixes, *fix)
	}

	if len(fixes) == 0 {
		fmt.Println("⚠️  No automatic fixes available for these violations")
		return result, nil
	}

	result.Fixes = fixes

	// Step 3: Create backup if needed
	if opts.Backup && !opts.DryRun {
		if err := f.writer.Backup(path); err != nil {
			return nil, fmt.Errorf("backup failed: %w", err)
		}
		fmt.Printf("📦 Created backup: %s.backup\n\n", path)
	}

	// Step 4: Apply fixes
	if opts.DryRun {
		f.printDryRun(fixes)
		return result, nil
	}

	for i, fix := range fixes {
		// Interactive mode: prompt before applying
		if opts.Interactive {
			if !f.promptUser(i+1, len(fixes), fix) {
				result.Skipped++
				continue
			}
		}

		// Apply the fix
		if err := f.writer.ApplyFix(path, &fix); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to apply fix for %s: %v", fix.Control, err))
			fmt.Printf("❌ Failed: %s\n", err)
			continue
		}

		result.Fixed++
		if !opts.Interactive {
			fmt.Printf("✅ %s\n", fix.Description)
		}
	}

	// Step 5: Re-scan to verify
	if !opts.DryRun && result.Fixed > 0 {
		fmt.Println("\n🔍 Verifying fixes...")
		newScanResult, err := f.scanner.ScanPath(path)
		if err != nil {
			return result, fmt.Errorf("verification scan failed: %w", err)
		}
		result.Remaining = len(newScanResult.Violations)
	}

	// Step 6: Print summary
	f.printSummary(result)

	return result, nil
}

// printDryRun shows what would be fixed
func (f *Fixer) printDryRun(fixes []Fix) {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("DRY RUN - No changes will be made")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	for i, fix := range fixes {
		fmt.Printf("%d. %s - %s\n", i+1, fix.Control, fix.Description)
		fmt.Println()

		if fix.Action == "create_resource" {
			fmt.Println("Would add:")
			fmt.Println()
			fmt.Println(f.indentCode(fix.Code))
		} else {
			fmt.Printf("Would modify %s.%s:\n", fix.ResourceType, fix.ResourceName)
			fmt.Println()
			fmt.Println(f.indentCode(fix.Code))
		}

		fmt.Println()
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		fmt.Println()
	}

	fmt.Printf("💡 Run without --dry-run to apply %d fix(es)\n", len(fixes))
}

// promptUser asks the user if they want to apply a fix
func (f *Fixer) promptUser(current, total int, fix Fix) bool {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("%d/%d: %s - %s\n", current, total, fix.Control, fix.Description)
	fmt.Println()

	if fix.Action == "create_resource" {
		fmt.Println("Will add:")
		fmt.Println()
		fmt.Println(f.indentCode(fix.Code))
	} else {
		fmt.Printf("Will modify %s.%s:\n", fix.ResourceType, fix.ResourceName)
		fmt.Println()
		fmt.Println(f.indentCode(fix.Code))
	}

	fmt.Println()
	fmt.Print("Apply this fix? [Y/n/skip/quit] ")

	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	switch response {
	case "q", "quit":
		fmt.Println("\n🛑 Stopping")
		os.Exit(0)
		return false
	case "s", "skip":
		fmt.Println("⏭️  Skipped")
		fmt.Println()
		return false
	case "n", "no":
		fmt.Println("⏭️  Skipped")
		fmt.Println()
		return false
	case "y", "yes", "":
		fmt.Println("✅ Applied")
		fmt.Println()
		return true
	default:
		fmt.Println("⏭️  Skipped (invalid response)")
		fmt.Println()
		return false
	}
}

// indentCode adds indentation to code for display
func (f *Fixer) indentCode(code string) string {
	lines := strings.Split(code, "\n")
	var indented []string
	for _, line := range lines {
		if line != "" {
			indented = append(indented, "  "+line)
		}
	}
	return strings.Join(indented, "\n")
}

// printSummary prints the final summary
func (f *Fixer) printSummary(result *FixResult) {
	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("Summary")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if result.Fixed > 0 {
		fmt.Printf("✅ Fixed: %d\n", result.Fixed)
	}

	if result.Skipped > 0 {
		fmt.Printf("⏭️  Skipped: %d\n", result.Skipped)
	}

	if result.Failed > 0 {
		fmt.Printf("❌ Failed: %d\n", result.Failed)
		for _, err := range result.Errors {
			fmt.Printf("   - %s\n", err)
		}
	}

	if result.Remaining > 0 {
		fmt.Printf("\n⚠️  %d violation(s) remaining\n", result.Remaining)
	} else if result.Fixed > 0 {
		fmt.Println("\n🎉 All fixable violations resolved!")
	}

	if result.Fixed > 0 {
		fmt.Println("\n💡 Next steps:")
		fmt.Println("   1. Review the changes")
		fmt.Println("   2. Run 'terraform fmt' to format")
		fmt.Println("   3. Run 'terraform validate' to verify")
		fmt.Println("   4. Run 'terraform plan' to preview infrastructure changes")
	}
}
