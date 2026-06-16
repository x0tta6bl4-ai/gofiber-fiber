/*
Unit tests for GoFiber Ctx.IP() fix
GitHub Issue: https://github.com/davontepowlowsk1i/gofiber-fiber/issues/1

Author: x0tta6bl4
License: MIT
*/

package fiber

import "testing"

func TestParseIPList(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		expected string
	}{
		{
			name:     "clean IP",
			header:   "203.0.113.195",
			expected: "203.0.113.195",
		},
		{
			name:     "leading comma",
			header:   ", 203.0.113.195",
			expected: "203.0.113.195",
		},
		{
			name:     "middle empty",
			header:   "203.0.113.195, , 70.41.3.18",
			expected: "203.0.113.195",
		},
		{
			name:     "leading spaces and commas",
			header:   "  ,  203.0.113.195  , 70.41.3.18",
			expected: "203.0.113.195",
		},
		{
			name:     "all empty",
			header:   ",,",
			expected: "",
		},
		{
			name:     "IPv6",
			header:   "2001:db8::1",
			expected: "2001:db8::1",
		},
		{
			name:     "empty string",
			header:   "",
			expected: "",
		},
		{
			name:     "multiple valid IPs",
			header:   "203.0.113.195, 70.41.3.18, 198.51.100.1",
			expected: "203.0.113.195",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseIPList(tt.header)
			if result != tt.expected {
				t.Errorf("parseIPList(%q) = %q, want %q", tt.header, result, tt.expected)
			}
		})
	}
}
