package services

import (
	"testing"
)

func TestGenerateKey(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{"default prefix", ""},
		{"custom prefix", "TEST"},
		{"pro prefix", "PRO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := GenerateKey(tt.prefix)
			if err != nil {
				t.Fatalf("GenerateKey() error = %v", err)
			}

			if !ValidateKeyFormat(key) {
				t.Errorf("GenerateKey() = %v, invalid format", key)
			}

			// 检查前缀
			expectedPrefix := tt.prefix
			if expectedPrefix == "" {
				expectedPrefix = DefaultPrefix
			}
			if key[:len(expectedPrefix)] != expectedPrefix {
				t.Errorf("GenerateKey() prefix = %v, want %v", key[:len(expectedPrefix)], expectedPrefix)
			}
		})
	}
}

func TestGenerateKey_Uniqueness(t *testing.T) {
	keys := make(map[string]bool)
	count := 1000

	for i := 0; i < count; i++ {
		key, err := GenerateKey("")
		if err != nil {
			t.Fatalf("GenerateKey() error = %v", err)
		}

		if keys[key] {
			t.Errorf("GenerateKey() generated duplicate key: %v", key)
		}
		keys[key] = true
	}
}

func TestValidateKeyFormat(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		valid bool
	}{
		{"valid key", "PRO-ABCD-EFGH-IJKL-MNOP", true},
		{"valid key with numbers", "PRO-A1B2-C3D4-E5F6-G7H8", true},
		{"short prefix", "P-ABCD-EFGH-IJKL-MNOP", true},
		{"long prefix", "PROFESSIONAL-ABCD-EFGH-IJKL-MNOP", true},
		{"missing segment", "PRO-ABCD-EFGH-IJKL", false},
		{"extra segment", "PRO-ABCD-EFGH-IJKL-MNOP-QRST", false},
		{"short segment", "PRO-ABC-EFGH-IJKL-MNOP", false},
		{"long segment", "PRO-ABCDE-EFGH-IJKL-MNOP", false},
		{"empty key", "", false},
		{"no prefix", "-ABCD-EFGH-IJKL-MNOP", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateKeyFormat(tt.key); got != tt.valid {
				t.Errorf("ValidateKeyFormat(%v) = %v, want %v", tt.key, got, tt.valid)
			}
		})
	}
}

func BenchmarkGenerateKey(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = GenerateKey("")
	}
}
