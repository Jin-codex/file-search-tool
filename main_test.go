package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")
	content := "hello world\nfoo bar\nhello go\n"
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	lines, err := searchFile(file, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0] != 1 || lines[1] != 3 {
		t.Fatalf("期望 [1 3]，实际 %v", lines)
	}
}
