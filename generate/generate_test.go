package generate

import (
	"os"
	"strings"
	"testing"
)

func TestGenerateASCIIArt(t *testing.T) {
	// Create a dummy valid banner containing 855 mock lines
	dummyBannerFile := "dummy_standard.txt"
	dummyLines := make([]string, 855)
	for i := range dummyLines {
		dummyLines[i] = "|"
	}
	content := strings.Join(dummyLines, "\n")

	if err := os.WriteFile(dummyBannerFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dummyBannerFile)

	// Test full orchestration pipeline
	err := GenerateASCIIArt("Go\\nLang", dummyBannerFile)
	if err != nil {
		t.Errorf("GenerateASCIIArt failed completely: %v", err)
	}
}
