// Copyright 2025 Kiln
// Licensed under the Apache License, Version 2.0

package fixer

import (
	"fmt"
	"os"
	"strings"
)

// FileWriter safely writes fixes to Terraform files
type FileWriter struct {
	backupSuffix string
}

// NewFileWriter creates a new file writer
func NewFileWriter() *FileWriter {
	return &FileWriter{
		backupSuffix: ".backup",
	}
}

// ApplyFix writes a fix to a Terraform file
func (w *FileWriter) ApplyFix(filename string, fix *Fix) error {
	// Read the file
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Apply the fix based on action type
	var newContent string
	switch fix.Action {
	case "create_resource":
		newContent, err = w.appendResource(string(content), fix)
	case "modify_resource":
		newContent, err = w.modifyResource(string(content), fix)
	default:
		return fmt.Errorf("unknown action: %s", fix.Action)
	}

	if err != nil {
		return err
	}

	// Write back to file
	if err := os.WriteFile(filename, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// appendResource appends a new resource to the end of the file
func (w *FileWriter) appendResource(content string, fix *Fix) (string, error) {
	// Ensure there's proper spacing
	if !strings.HasSuffix(content, "\n\n") {
		if strings.HasSuffix(content, "\n") {
			content += "\n"
		} else {
			content += "\n\n"
		}
	}

	// Add the new resource
	content += fix.Code + "\n"

	return content, nil
}

// modifyResource modifies an existing resource in the file
func (w *FileWriter) modifyResource(content string, fix *Fix) (string, error) {
	// Find the resource block
	resourceDecl := fmt.Sprintf("resource \"%s\" \"%s\"", fix.ResourceType, fix.ResourceName)

	// Find the start of the resource
	startIdx := strings.Index(content, resourceDecl)
	if startIdx == -1 {
		return "", fmt.Errorf("resource not found: %s.%s", fix.ResourceType, fix.ResourceName)
	}

	// Find the opening brace
	openBraceIdx := strings.Index(content[startIdx:], "{")
	if openBraceIdx == -1 {
		return "", fmt.Errorf("malformed resource: no opening brace found")
	}
	openBraceIdx += startIdx

	// Find the closing brace by counting braces
	braceCount := 0
	closeBraceIdx := -1
	for i := openBraceIdx; i < len(content); i++ {
		if content[i] == '{' {
			braceCount++
		} else if content[i] == '}' {
			braceCount--
			if braceCount == 0 {
				closeBraceIdx = i
				break
			}
		}
	}

	if closeBraceIdx == -1 {
		return "", fmt.Errorf("malformed resource: no closing brace found")
	}

	// Find the last line before the closing brace
	insertIdx := closeBraceIdx

	// Back up to find a good insertion point (after last non-whitespace character)
	for i := closeBraceIdx - 1; i > openBraceIdx; i-- {
		if content[i] != ' ' && content[i] != '\t' && content[i] != '\n' {
			insertIdx = i + 1
			break
		}
	}

	// Insert the new attributes
	newContent := content[:insertIdx] + "\n" + fix.Code + "\n" + content[insertIdx:]

	return newContent, nil
}

// Backup creates a backup of a file
func (w *FileWriter) Backup(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file for backup: %w", err)
	}

	backupFile := filename + w.backupSuffix
	if err := os.WriteFile(backupFile, content, 0644); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	return nil
}

// Restore restores a file from its backup
func (w *FileWriter) Restore(filename string) error {
	backupFile := filename + w.backupSuffix

	content, err := os.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	if err := os.WriteFile(filename, content, 0644); err != nil {
		return fmt.Errorf("failed to restore file: %w", err)
	}

	return nil
}

// HasBackup checks if a backup exists for a file
func (w *FileWriter) HasBackup(filename string) bool {
	backupFile := filename + w.backupSuffix
	_, err := os.Stat(backupFile)
	return err == nil
}

// RemoveBackup removes a backup file
func (w *FileWriter) RemoveBackup(filename string) error {
	backupFile := filename + w.backupSuffix
	return os.Remove(backupFile)
}
