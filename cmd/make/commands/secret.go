package commands

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var SecretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Generate a new secret key and save to .env file",
	Run:   generateSecret,
}

func generateSecret(cmd *cobra.Command, args []string) {
	secretKey := make([]byte, 32)
	_, err := rand.Read(secretKey)
	if err != nil {
		fmt.Printf("Error generating secret key: %v\n", err)
		os.Exit(1)
	}

	encodedKey := base64.URLEncoding.EncodeToString(secretKey)

	projectRoot, err := findProjectRoot()
	if err != nil {
		fmt.Printf("Error finding project root: %v\n", err)
		os.Exit(1)
	}

	envPath := filepath.Join(projectRoot, ".env")

	var existingContent string
	if _, err := os.Stat(envPath); err == nil {
		content, err := os.ReadFile(envPath)
		if err != nil {
			fmt.Printf("Error reading existing .env file: %v\n", err)
			os.Exit(1)
		}
		existingContent = string(content)
	}

	newContent := updateOrAddEnvVariable(existingContent, "SECRET_KEY", encodedKey)

	err = os.WriteFile(envPath, []byte(newContent), 0644)
	if err != nil {
		fmt.Printf("Error writing to .env file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Secret key generated and saved to %s\n", envPath)
	fmt.Printf("🔑 SECRET_KEY=%s\n", encodedKey)
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func updateOrAddEnvVariable(content, key, value string) string {
	var lines []string
	keyFound := false
	keyPrefix := key + "="

	if content != "" {
		start := 0
		for i := 0; i < len(content); i++ {
			if content[i] == '\n' {
				line := content[start:i]
				start = i + 1

				if len(line) >= len(keyPrefix) && line[:len(keyPrefix)] == keyPrefix {
					lines = append(lines, keyPrefix+value)
					keyFound = true
				} else {
					lines = append(lines, line)
				}
			}
		}

		if start < len(content) {
			line := content[start:]
			if len(line) >= len(keyPrefix) && line[:len(keyPrefix)] == keyPrefix {
				lines = append(lines, keyPrefix+value)
				keyFound = true
			} else {
				lines = append(lines, line)
			}
		}
	}

	if !keyFound {
		lines = append(lines, keyPrefix+value)
	}

	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	if len(lines) > 0 {
		result += "\n"
	}

	return result
}
