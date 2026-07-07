package banner

import (
	"os"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	// Test case 1: Missing file
	_, err := LoadBanner("non_existent_file.txt")
	if err == nil || err.Error() != "Missing banner file" {
		t.Errorf("Expected 'Missing banner file' error, got: %v", err)
	}

	// Test case 2: Empty file
	emptyFile := "empty_test.txt"
	if err := os.WriteFile(emptyFile, []byte("   \n  "), 0644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(emptyFile)

	_, err = LoadBanner(emptyFile)
	if err == nil || err.Error() != "Empty banner file" {
		t.Errorf("Expected 'empty banner file' error, got: %v", err)
	}

	// Test case 3: Valid file loading & CR normalization (\r\n -> \n)
	validFile := "valid_test.txt"
	content := "line1\r\nline2\nline3"
	if err := os.WriteFile(validFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(validFile)

	lines, err := LoadBanner(validFile)
	if err != nil {
		t.Errorf("Unexpected error loading valid file: %v", err)
	}
	if len(lines) != 3 || lines[0] != "line1" || lines[1] != "line2" {
		t.Errorf("File lines were not properly split or normalized: %v", lines)
	}
}
