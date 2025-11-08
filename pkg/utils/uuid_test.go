package utils

import "testing"

func TestIsUUID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid UUID v4",
			input: "550e8400-e29b-41d4-a716-446655440000",
			want:  true,
		},
		{
			name:  "valid UUID v1",
			input: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			want:  true,
		},
		{
			name:  "invalid UUID - not enough segments",
			input: "550e8400-e29b-41d4-a716",
			want:  false,
		},
		{
			name:  "invalid UUID - invalid characters",
			input: "550e8400-e29b-41d4-a716-44665544000g",
			want:  false,
		},
		{
			name:  "invalid UUID - empty string",
			input: "",
			want:  false,
		},
		{
			name:  "invalid UUID - random text",
			input: "not-a-uuid",
			want:  false,
		},
		{
			name:  "invalid UUID - numbers only",
			input: "12345678901234567890123456789012",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsUUID(tt.input)
			if got != tt.want {
				t.Errorf("IsUUID(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
