// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package fixer

import "github.com/usekiln/kiln/pkg/scanner"

// Fix represents a single remediation for a compliance violation
type Fix struct {
	ViolationID  string // Unique ID for the violation being fixed
	Control      string // SOC2 control (e.g., "CC6.6")
	ResourceType string // Terraform resource type (e.g., "aws_s3_bucket")
	ResourceName string // Name of the resource
	Action       string // "create_resource" or "modify_resource"
	Code         string // HCL code to add
	Description  string // Human-readable description of the fix
	InsertAfter  string // Resource name to insert after (for create_resource)
}

// FixOptions configures how fixes are applied
type FixOptions struct {
	Interactive bool // Prompt before each fix
	DryRun      bool // Show what would be fixed without applying
	Backup      bool // Create backup files before modifying
}

// FixResult contains the results of a fix operation
type FixResult struct {
	Fixed     int      // Number of fixes successfully applied
	Skipped   int      // Number of fixes skipped by user
	Failed    int      // Number of fixes that failed
	Remaining int      // Number of violations remaining after fixes
	Fixes     []Fix    // All fixes that were generated
	Errors    []string // Any errors encountered
}

// FixTemplate defines how to generate a fix for a specific violation type
type FixTemplate struct {
	Control      string                                      // SOC2 control ID
	ResourceType string                                      // Terraform resource type
	Description  string                                      // What this fix does
	Generate     func(finding scanner.Finding) (*Fix, error) // Function to generate the fix
}
