package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

func detectPackageBytes(content []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		prefix := "package "
		after, found := strings.CutPrefix(line, prefix)
		if found {
			return strings.TrimSpace(after)
		}
	}
	return ""
}

// Detect the Go package in the current directory
func DetectPackage() (string, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return "", err
		}
		pkg := detectPackageBytes(content)
		if pkg != "" {
			return pkg, nil
		}
	}
	return "", fmt.Errorf("cannot detect package")
}
