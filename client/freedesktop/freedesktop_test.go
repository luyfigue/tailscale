// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package freedesktop

import (
	"strings"
	"testing"
)

func TestEscape(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{
			name:  "no illegal chars",
			input: "/home/user",
			want:  "/home/user",
		},
		{
			name:  "char without escape",
			input: "/home/user\t",
			want:  "\"/home/user\t\"",
		},
		{
			name:  "char with escape",
			input: "/home/user\\",
			want:  "\"/home/user\\\\\"",
		},
		{
			name:  "all illegal chars",
			input: "/home/user" + needsEscape,
			want:  "\"/home/user \t\n\\\"'\\\\><~|&;\\$*?#()\\`\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Quote(tt.input)
			if strings.Compare(got, tt.want) != 0 {
				t.Errorf("expected %s, got %s", tt.want, got)
			}
		})
	}
}
