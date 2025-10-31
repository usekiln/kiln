// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package fixer

import (
	"strings"
	"testing"

	"github.com/usekiln/kiln/pkg/scanner"
)

func TestFixGenerator_S3Encryption(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-1",
		Control:  "CC6.6",
		Resource: "aws_s3_bucket.test_bucket",
		Message:  "S3 bucket lacks encryption",
	}

	fix, err := gen.Generate(finding)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if fix == nil {
		t.Fatal("Expected fix, got nil")
	}

	if fix.Action != "create_resource" {
		t.Errorf("Expected action 'create_resource', got '%s'", fix.Action)
	}

	if !strings.Contains(fix.Code, "aws_s3_bucket_server_side_encryption_configuration") {
		t.Error("Expected fix code to contain encryption configuration resource")
	}

	if !strings.Contains(fix.Code, "test_bucket") {
		t.Error("Expected fix code to reference the bucket name")
	}

	if !strings.Contains(fix.Code, "AES256") {
		t.Error("Expected fix code to specify AES256 encryption")
	}
}

func TestFixGenerator_S3PublicAccessBlock(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-2",
		Control:  "CC6.1",
		Resource: "aws_s3_bucket.public_bucket",
		Message:  "S3 bucket allows public access",
	}

	fix, err := gen.Generate(finding)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if fix == nil {
		t.Fatal("Expected fix, got nil")
	}

	if fix.Action != "create_resource" {
		t.Errorf("Expected action 'create_resource', got '%s'", fix.Action)
	}

	if !strings.Contains(fix.Code, "aws_s3_bucket_public_access_block") {
		t.Error("Expected fix code to contain public access block resource")
	}

	if !strings.Contains(fix.Code, "block_public_acls") {
		t.Error("Expected fix code to block public ACLs")
	}

	if !strings.Contains(fix.Code, "block_public_policy") {
		t.Error("Expected fix code to block public policies")
	}
}

func TestFixGenerator_RDSEncryption(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-3",
		Control:  "CC6.6",
		Resource: "aws_db_instance.primary",
		Message:  "RDS instance not encrypted",
	}

	fix, err := gen.Generate(finding)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if fix == nil {
		t.Fatal("Expected fix, got nil")
	}

	if fix.Action != "modify_resource" {
		t.Errorf("Expected action 'modify_resource', got '%s'", fix.Action)
	}

	if !strings.Contains(fix.Code, "storage_encrypted = true") {
		t.Error("Expected fix code to enable storage encryption")
	}
}

func TestFixGenerator_RDSBackups(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-4",
		Control:  "CC7.1",
		Resource: "aws_db_instance.primary",
		Message:  "RDS instance lacks backup retention",
	}

	fix, err := gen.Generate(finding)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if fix == nil {
		t.Fatal("Expected fix, got nil")
	}

	if fix.Action != "modify_resource" {
		t.Errorf("Expected action 'modify_resource', got '%s'", fix.Action)
	}

	if !strings.Contains(fix.Code, "backup_retention_period") {
		t.Error("Expected fix code to set backup retention period")
	}

	if !strings.Contains(fix.Code, "backup_window") {
		t.Error("Expected fix code to set backup window")
	}
}

func TestFixGenerator_HTTPSListener(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-5",
		Control:  "CC6.7",
		Resource: "aws_lb_listener.app",
		Message:  "Load balancer lacks HTTPS listener",
	}

	fix, err := gen.Generate(finding)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if fix == nil {
		t.Fatal("Expected fix, got nil")
	}

	if fix.Action != "create_resource" {
		t.Errorf("Expected action 'create_resource', got '%s'", fix.Action)
	}

	if !strings.Contains(fix.Code, "protocol          = \"HTTPS\"") {
		t.Error("Expected fix code to specify HTTPS protocol")
	}

	if !strings.Contains(fix.Code, "port              = \"443\"") {
		t.Error("Expected fix code to use port 443")
	}
}

func TestFixGenerator_UnsupportedViolation(t *testing.T) {
	gen := NewFixGenerator()

	finding := scanner.Finding{
		ID:       "test-6",
		Control:  "CC9.9",
		Resource: "aws_unsupported_resource.test",
		Message:  "Unsupported violation",
	}

	_, err := gen.Generate(finding)
	if err == nil {
		t.Error("Expected error for unsupported violation, got nil")
	}
}

func TestFixGenerator_ExtractResourceName(t *testing.T) {
	gen := NewFixGenerator()

	tests := []struct {
		input    string
		expected string
	}{
		{"aws_s3_bucket.my_bucket", "my_bucket"},
		{"aws_db_instance.primary", "primary"},
		{"aws_lb_listener.app_lb", "app_lb"},
	}

	for _, test := range tests {
		result := gen.extractResourceName(test.input)
		if result != test.expected {
			t.Errorf("extractResourceName(%s) = %s, expected %s",
				test.input, result, test.expected)
		}
	}
}
