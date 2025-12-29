package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// GenerateHandler creates HTTP handler files in internal/interfaces/http/handler/[name]
func GenerateHandler(name string) error {
	name = strings.ToLower(name)
	handlerName := strings.Title(name) + "Handler"
	folderName := name

	// Create directory
	dir := filepath.Join("internal", "interfaces", "http", "handler", folderName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Generate handler.go
	if err := generateFile(filepath.Join(dir, "handler.go"), handlerTemplate, map[string]string{
		"HandlerName": handlerName,
		"Name":        strings.Title(name),
		"LowerCase":   strings.ToLower(name),
	}); err != nil {
		return err
	}

	// Generate request.go
	if err := generateFile(filepath.Join(dir, "request.go"), requestTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	// Generate response.go
	if err := generateFile(filepath.Join(dir, "response.go"), responseTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	return nil
}

// GenerateDomain creates domain layer files in internal/domain/[name]
func GenerateDomain(name string) error {
	name = strings.ToLower(name)
	folderName := name

	// Create directory
	dir := filepath.Join("internal", "domain", folderName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Generate entity.go
	if err := generateFile(filepath.Join(dir, "entity.go"), entityTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	// Generate repository.go
	if err := generateFile(filepath.Join(dir, "repository.go"), repositoryTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	// Generate service.go
	if err := generateFile(filepath.Join(dir, "service.go"), serviceTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	// Generate value.go
	if err := generateFile(filepath.Join(dir, "value.go"), valueTemplate, map[string]string{
		"Name":      strings.Title(name),
		"LowerCase": strings.ToLower(name),
	}); err != nil {
		return err
	}

	return nil
}

// generateFile creates a file from template with provided data
func generateFile(filePath string, tmpl string, data map[string]string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filePath, err)
	}
	defer file.Close()

	t := template.Must(template.New("").Parse(tmpl))
	return t.Execute(file, data)
}
