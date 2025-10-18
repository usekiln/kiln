// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package scanner

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed policies/**/*.rego
var embeddedPolicies embed.FS

// Framework represents a compliance framework
type Framework string

const (
	FrameworkSOC2    Framework = "soc2"
	FrameworkHIPAA   Framework = "hipaa"
	FrameworkFedRAMP Framework = "fedramp"
	FrameworkNIST    Framework = "nist"
)

// Scanner is the main compliance scanner
type Scanner struct {
	evaluator *OPAEvaluator
	framework Framework
}

// New creates a new Scanner
// If policyPaths is empty, uses embedded policies for the default framework (SOC2)
func New(policyPaths []string) (*Scanner, error) {
	return NewWithFramework(FrameworkSOC2, policyPaths)
}

// NewWithFramework creates a scanner for a specific compliance framework
func NewWithFramework(framework Framework, policyPaths []string) (*Scanner, error) {
	// If custom policy paths provided, use those
	if len(policyPaths) > 0 && policyPaths[0] != "" {
		evaluator, err := NewOPAEvaluatorWithFramework(policyPaths, string(framework))
		if err != nil {
			return nil, fmt.Errorf("initialize OPA: %w", err)
		}
		return &Scanner{
			evaluator: evaluator,
			framework: framework,
		}, nil
	}

	// Use embedded policies for the framework
	return newWithEmbeddedPolicies(framework)
}

// newWithEmbeddedPolicies creates a scanner using policies embedded in the binary
func newWithEmbeddedPolicies(framework Framework) (*Scanner, error) {
	// Create temp directory for policies
	tempDir, err := os.MkdirTemp("", "kiln-policies-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	// Extract embedded policies to temp directory
	err = extractEmbeddedPolicies(tempDir, framework)
	if err != nil {
		os.RemoveAll(tempDir)
		return nil, fmt.Errorf("extract policies: %w", err)
	}

	// Create evaluator with extracted policies
	policyPath := filepath.Join(tempDir, "policies", string(framework))
	evaluator, err := NewOPAEvaluatorWithFramework([]string{policyPath}, string(framework))
	if err != nil {
		os.RemoveAll(tempDir)
		return nil, fmt.Errorf("initialize OPA: %w", err)
	}

	return &Scanner{
		evaluator: evaluator,
		framework: framework,
	}, nil
}

// extractEmbeddedPolicies extracts embedded policy files to a directory
func extractEmbeddedPolicies(baseDir string, framework Framework) error {
	// Create policies/{framework} directory structure
	policyDir := filepath.Join(baseDir, "policies", string(framework))
	err := os.MkdirAll(policyDir, 0755)
	if err != nil {
		return err
	}

	// Path to framework policies in embedded FS
	embedPath := filepath.Join("policies", string(framework))

	// Check if framework exists
	_, err = embeddedPolicies.ReadDir(embedPath)
	if err != nil {
		return fmt.Errorf("framework %s not found: %w", framework, err)
	}

	// Walk through embedded files
	return fs.WalkDir(embeddedPolicies, embedPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		// Only process .rego files
		if !strings.HasSuffix(path, ".rego") {
			return nil
		}

		// Read embedded file
		content, err := embeddedPolicies.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded file %s: %w", path, err)
		}

		// Write to temp directory
		filename := filepath.Base(path)
		destPath := filepath.Join(policyDir, filename)
		err = os.WriteFile(destPath, content, 0644)
		if err != nil {
			return fmt.Errorf("write file %s: %w", destPath, err)
		}

		return nil
	})
}

// ListAvailableFrameworks returns all embedded frameworks
func ListAvailableFrameworks() ([]Framework, error) {
	entries, err := embeddedPolicies.ReadDir("policies")
	if err != nil {
		return nil, err
	}

	var frameworks []Framework
	for _, entry := range entries {
		if entry.IsDir() {
			frameworks = append(frameworks, Framework(entry.Name()))
		}
	}
	return frameworks, nil
}

// ScanPath scans a file or directory of Terraform files
func (s *Scanner) ScanPath(path string) (*Result, error) {
	// Check if path exists
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat path: %w", err)
	}

	// If it's a single file, scan it directly
	if !info.IsDir() {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read file: %w", err)
		}
		return s.Scan(content)
	}

	// If it's a directory, scan all .tf files
	return s.ScanDirectory(path)
}

// ScanDirectory scans all .tf files in a directory and subdirectories
func (s *Scanner) ScanDirectory(dirPath string) (*Result, error) {
	var allContent []byte
	fileCount := 0

	// Walk the directory tree
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Only process .tf files
		if !strings.HasSuffix(path, ".tf") {
			return nil
		}

		// Skip .terraform directory
		if strings.Contains(path, ".terraform") {
			return nil
		}

		// Read file
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		// Append content with a newline separator
		allContent = append(allContent, content...)
		allContent = append(allContent, []byte("\n\n")...)
		fileCount++

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk directory: %w", err)
	}

	if fileCount == 0 {
		return nil, fmt.Errorf("no .tf files found in %s", dirPath)
	}

	fmt.Printf("📁 Scanning %d Terraform files in %s\n\n", fileCount, dirPath)

	// Scan all content together
	return s.Scan(allContent)
}

// ScanFiles scans multiple specific files
func (s *Scanner) ScanFiles(paths []string) (*Result, error) {
	var allContent []byte

	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		allContent = append(allContent, content...)
		allContent = append(allContent, []byte("\n\n")...)
	}

	fmt.Printf("📁 Scanning %d Terraform files\n\n", len(paths))

	return s.Scan(allContent)
}

// Scan performs a compliance scan on Terraform content
func (s *Scanner) Scan(tfContent []byte) (*Result, error) {
	// 1. Parse Terraform
	data, err := ParseTerraform(tfContent)
	if err != nil {
		return nil, fmt.Errorf("parse terraform: %w", err)
	}

	// 2. Evaluate with OPA
	result, err := s.evaluator.Evaluate(data)
	if err != nil {
		return nil, fmt.Errorf("evaluate policies: %w", err)
	}

	return result, nil
}
