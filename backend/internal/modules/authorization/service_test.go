package authorization

import (
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeInput(t *testing.T) {
	tests := []struct {
		name        string
		input       Input
		wantKey     string
		wantPerms   []string
		wantInvalid string
	}{
		{
			name:        "normalizes and sorts",
			input:       Input{DisplayName: "  Student Support ", Permissions: []string{"school.roles.read", "school.profile.read"}},
			wantKey:     "student_support",
			wantPerms:   []string{"school.profile.read", "school.roles.read"},
			wantInvalid: "",
		},
		{
			name:        "numeric first character gets a stable prefix",
			input:       Input{DisplayName: "2026 helpers", Permissions: []string{"school.profile.read"}},
			wantKey:     "role_2026_helpers",
			wantPerms:   []string{"school.profile.read"},
			wantInvalid: "",
		},
		{
			name:        "long numeric name keeps role key within database limit",
			input:       Input{DisplayName: "2" + strings.Repeat("x", 119), Permissions: []string{"school.profile.read"}},
			wantKey:     "role_2" + strings.Repeat("x", 58),
			wantPerms:   []string{"school.profile.read"},
			wantInvalid: "",
		},
		{
			name:        "duplicate permissions rejected",
			input:       Input{DisplayName: "Helpers", Permissions: []string{"school.profile.read", "school.profile.read"}},
			wantInvalid: "permissions",
		},
		{
			name:        "punctuation-only name rejected",
			input:       Input{DisplayName: "---", Permissions: []string{"school.profile.read"}},
			wantInvalid: "displayName",
		},
		{
			name:        "empty permission list rejected",
			input:       Input{DisplayName: "Helpers"},
			wantInvalid: "permissions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, permissions, err := normalizeInput(tt.input)
			if tt.wantInvalid != "" {
				validation, ok := err.(*ValidationError)
				if !ok || validation.Field != tt.wantInvalid {
					t.Fatalf("error = %v, want field %q", err, tt.wantInvalid)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := roleKey(role.DisplayName); got != tt.wantKey {
				t.Fatalf("key = %q, want %q", got, tt.wantKey)
			}
			if !reflect.DeepEqual(permissions, tt.wantPerms) {
				t.Fatalf("permissions = %#v, want %#v", permissions, tt.wantPerms)
			}
		})
	}
}
