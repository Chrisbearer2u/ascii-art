package render

import "testing"

func TestRenderLine(t *testing.T) {
	// Creating a mocked banner array with sufficient lines
	mockBanner := make([]string, 1000)
	for i := range mockBanner {
		mockBanner[i] = "X"
	}

	// Test case 1: Valid printable character index space
	err := RenderLine("A", 1, mockBanner)
	if err != nil {
		t.Errorf("Unexpected error rendering valid character: %v", err)
	}

	// Test case 2: Out of bounds index mapping (e.g., character out of bounds for small banner)
	smallBanner := make([]string, 10)
	err = RenderLine("A", 1, smallBanner) // 'A' (65) -> index = (65-32)*9 + 1 = 298 -> out of bounds
	if err == nil {
		t.Error("Expected an 'incomplete banner file' error due to index out of bounds, got nil")
	}
}
