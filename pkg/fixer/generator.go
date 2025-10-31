// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package fixer

import (
	"fmt"
	"strings"

	"github.com/usekiln/kiln/pkg/scanner"
)

// FixGenerator generates remediation code for compliance violations
type FixGenerator struct {
	templates map[string]FixTemplate
}

// NewFixGenerator creates a new fix generator
func NewFixGenerator() *FixGenerator {
	g := &FixGenerator{
		templates: make(map[string]FixTemplate),
	}

	// Register fix templates
	g.registerTemplates()

	return g
}

// registerTemplates registers all fix templates
func (g *FixGenerator) registerTemplates() {
	// CC6.6 - S3 Encryption
	g.registerTemplate(FixTemplate{
		Control:      "CC6.6",
		ResourceType: "aws_s3_bucket",
		Description:  "Add server-side encryption to S3 bucket",
		Generate:     g.generateS3Encryption,
	})

	// CC6.1 - S3 Public Access Block
	g.registerTemplate(FixTemplate{
		Control:      "CC6.1",
		ResourceType: "aws_s3_bucket",
		Description:  "Block public access to S3 bucket",
		Generate:     g.generateS3PublicAccessBlock,
	})

	// CC6.6 - RDS Encryption
	g.registerTemplate(FixTemplate{
		Control:      "CC6.6",
		ResourceType: "aws_db_instance",
		Description:  "Enable storage encryption for RDS instance",
		Generate:     g.generateRDSEncryption,
	})

	// CC7.1 - RDS Backups
	g.registerTemplate(FixTemplate{
		Control:      "CC7.1",
		ResourceType: "aws_db_instance",
		Description:  "Configure backup retention for RDS instance",
		Generate:     g.generateRDSBackups,
	})

	// CC6.7 - HTTPS Listener
	g.registerTemplate(FixTemplate{
		Control:      "CC6.7",
		ResourceType: "aws_lb_listener",
		Description:  "Configure HTTPS listener for load balancer",
		Generate:     g.generateHTTPSListener,
	})
}

// registerTemplate adds a fix template
func (g *FixGenerator) registerTemplate(template FixTemplate) {
	key := template.Control + ":" + template.ResourceType
	g.templates[key] = template
}

// Generate generates a fix for a violation
func (g *FixGenerator) Generate(finding scanner.Finding) (*Fix, error) {
	// Extract resource type from resource path
	resourceType := g.extractResourceType(finding.Resource)

	// Look up template
	key := finding.Control + ":" + resourceType
	template, ok := g.templates[key]
	if !ok {
		return nil, fmt.Errorf("no fix template for %s on %s", finding.Control, resourceType)
	}

	// Generate the fix
	return template.Generate(finding)
}

// extractResourceType extracts the resource type from a resource path
// e.g., "aws_s3_bucket.my_bucket" -> "aws_s3_bucket"
func (g *FixGenerator) extractResourceType(resourcePath string) string {
	parts := strings.Split(resourcePath, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return resourcePath
}

// extractResourceName extracts the resource name from a resource path
// e.g., "aws_s3_bucket.my_bucket" -> "my_bucket"
func (g *FixGenerator) extractResourceName(resourcePath string) string {
	parts := strings.Split(resourcePath, ".")
	if len(parts) > 1 {
		return parts[1]
	}
	return resourcePath
}

// generateS3Encryption generates a fix for S3 bucket encryption
func (g *FixGenerator) generateS3Encryption(finding scanner.Finding) (*Fix, error) {
	resourceName := g.extractResourceName(finding.Resource)

	code := fmt.Sprintf(`resource "aws_s3_bucket_server_side_encryption_configuration" "%s" {
  bucket = aws_s3_bucket.%s.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}`, resourceName, resourceName)

	return &Fix{
		ViolationID:  finding.ID,
		Control:      finding.Control,
		ResourceType: "aws_s3_bucket_server_side_encryption_configuration",
		ResourceName: resourceName,
		Action:       "create_resource",
		Code:         code,
		Description:  fmt.Sprintf("Add encryption to S3 bucket '%s'", resourceName),
		InsertAfter:  finding.Resource,
	}, nil
}

// generateS3PublicAccessBlock generates a fix for S3 public access
func (g *FixGenerator) generateS3PublicAccessBlock(finding scanner.Finding) (*Fix, error) {
	resourceName := g.extractResourceName(finding.Resource)

	code := fmt.Sprintf(`resource "aws_s3_bucket_public_access_block" "%s" {
  bucket = aws_s3_bucket.%s.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}`, resourceName, resourceName)

	return &Fix{
		ViolationID:  finding.ID,
		Control:      finding.Control,
		ResourceType: "aws_s3_bucket_public_access_block",
		ResourceName: resourceName,
		Action:       "create_resource",
		Code:         code,
		Description:  fmt.Sprintf("Block public access to S3 bucket '%s'", resourceName),
		InsertAfter:  finding.Resource,
	}, nil
}

// generateRDSEncryption generates a fix for RDS encryption
func (g *FixGenerator) generateRDSEncryption(finding scanner.Finding) (*Fix, error) {
	resourceName := g.extractResourceName(finding.Resource)

	code := `  storage_encrypted = true`

	return &Fix{
		ViolationID:  finding.ID,
		Control:      finding.Control,
		ResourceType: "aws_db_instance",
		ResourceName: resourceName,
		Action:       "modify_resource",
		Code:         code,
		Description:  fmt.Sprintf("Enable encryption for RDS instance '%s'", resourceName),
		InsertAfter:  "",
	}, nil
}

// generateRDSBackups generates a fix for RDS backups
func (g *FixGenerator) generateRDSBackups(finding scanner.Finding) (*Fix, error) {
	resourceName := g.extractResourceName(finding.Resource)

	code := `  backup_retention_period = 7
  backup_window          = "03:00-04:00"`

	return &Fix{
		ViolationID:  finding.ID,
		Control:      finding.Control,
		ResourceType: "aws_db_instance",
		ResourceName: resourceName,
		Action:       "modify_resource",
		Code:         code,
		Description:  fmt.Sprintf("Configure backups for RDS instance '%s'", resourceName),
		InsertAfter:  "",
	}, nil
}

// generateHTTPSListener generates a fix for HTTPS listener
func (g *FixGenerator) generateHTTPSListener(finding scanner.Finding) (*Fix, error) {
	resourceName := g.extractResourceName(finding.Resource)

	code := fmt.Sprintf(`resource "aws_lb_listener" "%s_https" {
  load_balancer_arn = aws_lb.%s.arn
  port              = "443"
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS-1-2-2017-01"
  certificate_arn   = "arn:aws:acm:region:account-id:certificate/certificate-id"

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.%s.arn
  }
}`, resourceName, resourceName, resourceName)

	return &Fix{
		ViolationID:  finding.ID,
		Control:      finding.Control,
		ResourceType: "aws_lb_listener",
		ResourceName: resourceName + "_https",
		Action:       "create_resource",
		Code:         code,
		Description:  fmt.Sprintf("Add HTTPS listener to load balancer '%s'", resourceName),
		InsertAfter:  finding.Resource,
	}, nil
}
