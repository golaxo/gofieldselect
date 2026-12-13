package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestInferType(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		source string
		line   int
		want   string
	}{
		"direct": {
			source: "package p\n//go:generate tool\ntype User struct{}\n",
			line:   2,
			want:   "User",
		},
		"comments and blank lines": {
			source: "package p\n//go:generate tool\n\n// User is a user.\ntype User struct{}\n",
			line:   2,
			want:   "User",
		},
		"second directive": {
			source: "package p\n//go:generate tool\ntype A struct{}\n//go:generate tool\ntype B struct{}\n",
			line:   4,
			want:   "B",
		},
		"grouped declaration": {
			source: "package p\n//go:generate tool\ntype ( User struct{} )\n",
			line:   2,
		},
		"alias": {
			source: "package p\n//go:generate tool\ntype User = struct{}\n",
			line:   2,
		},
		"non-struct": {
			source: "package p\n//go:generate tool\ntype User string\ntype Other struct{}\n",
			line:   2,
		},
		"intervening declaration": {
			source: "package p\n//go:generate tool\nvar x int\ntype User struct{}\n",
			line:   2,
		},
		"missing declaration": {
			source: "package p\n//go:generate tool\n",
			line:   2,
		},
		"wrong line": {
			source: "package p\n//go:generate tool\ntype User struct{}\n",
			line:   3,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "model.go")
			if err := os.WriteFile(path, []byte(tc.source), 0o600); err != nil {
				t.Fatal(err)
			}

			got, err := inferType(path, strconv.Itoa(tc.line))
			if tc.want == "" {
				if err == nil || !strings.Contains(err.Error(), "-type") {
					t.Fatalf("inferType() = %q, %v; want an error suggesting -type", got, err)
				}

				return
			}

			if err != nil || got != tc.want {
				t.Fatalf("inferType() = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestInferTypeMissingContext(t *testing.T) {
	t.Parallel()

	for _, line := range []string{"", "bad", "0"} {
		if _, err := inferType("", line); err == nil || !strings.Contains(err.Error(), "-type") {
			t.Errorf("inferType with GOLINE %q: got %v; want an error suggesting -type", line, err)
		}
	}
}
