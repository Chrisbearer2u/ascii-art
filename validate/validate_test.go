package validate

import "testing"

func TestValidateBannerSize(t *testing.T) {
	// Test short banner
	shortBanner := make([]string, 854)
	if err := ValidateBannerSize(shortBanner); err == nil {
		t.Error("Expected error for banner size < 855, got nil")
	}

	// Test valid banner length
	validBanner := make([]string, 855)
	if err := ValidateBannerSize(validBanner); err != nil {
		t.Errorf("Unexpected error for valid banner length: %v", err)
	}
}

func TestIsValidIndex(t *testing.T) {
	tests := []struct {
		index  int
		length int
		want   bool
	}{
		{0, 10, true},
		{5, 10, true},
		{9, 10, true},
		{-1, 10, false},
		{10, 10, false},
	}

	for _, test := range tests {
		if got := IsValidIndex(test.index, test.length); got != test.want {
			t.Errorf("IsValidIndex(%d, %d) = %t; want %t", test.index, test.length, got, test.want)
		}
	}
}
