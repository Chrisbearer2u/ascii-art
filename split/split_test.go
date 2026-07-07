package split

import (
	"reflect"
	"testing"
)

func TestSplitInput(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"Hello\\nWorld", []string{"Hello", "World"}},
		{"Solo", []string{"Solo"}},
		{"\\n\\n", []string{"", "", ""}},
	}

	for _, test := range tests {
		result := SplitInput(test.input)
		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("SplitInput(%q) = %v; want %v", test.input, result, test.expected)
		}
	}
}
