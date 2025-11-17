package homekitqr

import (
	"strings"
	"testing"
)

func TestValidatePairingCode(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"valid code 1", "00000000", true},
		{"valid code 2", "84131633", true},
		{"valid code 3", "12345678", true},
		{"too short", "1234567", false},
		{"too long", "123456789", false},
		{"contains letters", "1234567a", false},
		{"contains dash", "123-45-678", false},
		{"empty string", "", false},
		{"single digit", "1", false},
		{"non-numeric", "abcdefgh", false},
		{"mixed", "12a45678", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidatePairingCode(tt.code)
			if result != tt.expected {
				t.Errorf("ValidatePairingCode(%q) = %v, want %v", tt.code, result, tt.expected)
			}
		})
	}
}

func TestFormatPairingCode(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected string
	}{
		{"valid code", "84131633", "841-31-633"},
		{"another valid", "12345678", "123-45-678"},
		{"zeros", "00000000", "000-00-000"},
		{"invalid length", "1234567", "1234567"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPairingCode(tt.code)
			if result != tt.expected {
				t.Errorf("FormatPairingCode(%q) = %q, want %q", tt.code, result, tt.expected)
			}
		})
	}
}

func TestComposeSetupURI(t *testing.T) {
	tests := []struct {
		name        string
		config      SetupURIConfig
		expected    string
		expectError bool
	}{
		{
			name: "switch with password only",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "84131633",
				SetupID:     "",
			},
			expected:    "X-HM://0081YCYEP",
			expectError: false,
		},
		{
			name: "switch with password and setup ID",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "84131633",
				SetupID:     "3QYT",
			},
			expected:    "X-HM://0081YCYEP3QYT",
			expectError: false,
		},
		{
			name: "switch with BLE flag",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        4,
				PairingCode: "84131633",
				SetupID:     "3QYT",
			},
			expected:    "X-HM://0086E6GJ53QYT",
			expectError: false,
		},
		{
			name: "switch with IP+WAC flags",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        10, // 2 (IP) + 8 (WAC)
				PairingCode: "84131633",
				SetupID:     "3QYT",
			},
			expected:    "X-HM://008JPMYWH3QYT",
			expectError: false,
		},
		{
			name: "invalid pairing code - too short",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "1234567",
				SetupID:     "",
			},
			expected:    "",
			expectError: true,
		},
		{
			name: "invalid pairing code - not numeric",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "1234567a",
				SetupID:     "",
			},
			expected:    "",
			expectError: true,
		},
		{
			name: "invalid category",
			config: SetupURIConfig{
				Category:    Category("invalid"),
				Flag:        2,
				PairingCode: "84131633",
				SetupID:     "",
			},
			expected:    "",
			expectError: true,
		},
		{
			name: "invalid flag - too high",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        16,
				PairingCode: "84131633",
				SetupID:     "",
			},
			expected:    "",
			expectError: true,
		},
		{
			name: "invalid flag - negative",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        -1,
				PairingCode: "84131633",
				SetupID:     "",
			},
			expected:    "",
			expectError: true,
		},
		{
			name: "lightbulb category",
			config: SetupURIConfig{
				Category:    CategoryLightbulb,
				Flag:        2,
				PairingCode: "12345678",
				SetupID:     "",
			},
			expected:    "X-HM://00527Y91Q",
			expectError: false,
		},
		{
			name: "all zeros pairing code",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "00000000",
				SetupID:     "",
			},
			expected:    "X-HM://0080K9Q0W",
			expectError: false,
		},
		{
			name: "thermostat category",
			config: SetupURIConfig{
				Category:    CategoryThermostat,
				Flag:        2,
				PairingCode: "99999999",
				SetupID:     "ABCD",
			},
			expected:    "X-HM://0091QD3I7ABCD",
			expectError: false,
		},
		{
			name: "all connection flags",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        15, // NFC + IP + BLE + WAC
				PairingCode: "11111111",
				SetupID:     "",
			},
			expected:    "X-HM://008TLPN7R",
			expectError: false,
		},
		{
			name: "with version and reserved",
			config: SetupURIConfig{
				Category:    CategorySwitch,
				Flag:        2,
				PairingCode: "84131633",
				SetupID:     "",
				Version:     1,
				Reserved:    3,
			},
			expected:    "X-HM://3PIL4AECX",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ComposeSetupURI(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("ComposeSetupURI() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("ComposeSetupURI() unexpected error: %v", err)
				return
			}

			if result != tt.expected {
				t.Errorf("ComposeSetupURI() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestCategoryID(t *testing.T) {
	tests := []struct {
		name       string
		category   Category
		expectedID int
		expectedOK bool
	}{
		{"other", CategoryOther, 1, true},
		{"bridge", CategoryBridge, 2, true},
		{"fan", CategoryFan, 3, true},
		{"garage", CategoryGarage, 4, true},
		{"lightbulb", CategoryLightbulb, 5, true},
		{"doorLock", CategoryDoorLock, 6, true},
		{"outlet", CategoryOutlet, 7, true},
		{"switch", CategorySwitch, 8, true},
		{"thermostat", CategoryThermostat, 9, true},
		{"sensor", CategorySensor, 10, true},
		{"invalid", Category("invalid"), 0, false},
		{"empty", Category(""), 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ok := CategoryID(tt.category)

			if ok != tt.expectedOK {
				t.Errorf("CategoryID(%q) ok = %v, want %v", tt.category, ok, tt.expectedOK)
			}

			if tt.expectedOK && id != tt.expectedID {
				t.Errorf("CategoryID(%q) id = %d, want %d", tt.category, id, tt.expectedID)
			}
		})
	}
}

func TestValidCategory(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		expected bool
	}{
		{"switch", CategorySwitch, true},
		{"lightbulb", CategoryLightbulb, true},
		{"thermostat", CategoryThermostat, true},
		{"invalid", Category("invalid"), false},
		{"empty", Category(""), false},
		{"random", Category("randomtext"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidCategory(tt.category)
			if result != tt.expected {
				t.Errorf("ValidCategory(%q) = %v, want %v", tt.category, result, tt.expected)
			}
		})
	}
}

func TestAllCategories(t *testing.T) {
	cats := AllCategories()

	// Should have all 31 categories
	if len(cats) != 31 {
		t.Errorf("AllCategories() returned %d categories, want 31", len(cats))
	}

	// Check that all returned categories are valid
	for _, cat := range cats {
		if !ValidCategory(cat) {
			t.Errorf("AllCategories() returned invalid category: %q", cat)
		}
	}
}

// Benchmark tests
func BenchmarkComposeSetupURI(b *testing.B) {
	config := SetupURIConfig{
		Category:    CategorySwitch,
		Flag:        2,
		PairingCode: "84131633",
		SetupID:     "3QYT",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ComposeSetupURI(config)
	}
}

func BenchmarkValidatePairingCode(b *testing.B) {
	code := "84131633"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidatePairingCode(code)
	}
}

func TestComposeSetupURIEdgeCases(t *testing.T) {
	// Test with maximum values
	t.Run("maximum password value", func(t *testing.T) {
		config := SetupURIConfig{
			Category:    CategorySwitch,
			Flag:        15,
			PairingCode: "99999999",
			SetupID:     "",
		}
		uri, err := ComposeSetupURI(config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if uri == "" {
			t.Error("expected non-empty URI")
		}
	})

	// Test all valid categories produce URIs
	t.Run("all categories produce valid URIs", func(t *testing.T) {
		for _, cat := range AllCategories() {
			config := SetupURIConfig{
				Category:    cat,
				Flag:        2,
				PairingCode: "12345678",
				SetupID:     "",
			}
			uri, err := ComposeSetupURI(config)
			if err != nil {
				t.Errorf("category %s: unexpected error: %v", cat, err)
			}
			if !strings.HasPrefix(uri, "X-HM://") {
				t.Errorf("category %s: invalid URI format: %s", cat, uri)
			}
		}
	})
}

func TestFormatPairingCodeEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"9 chars", "123456789", "123456789"},
		{"7 chars", "1234567", "1234567"},
		{"with letters", "12345abc", "123-45-abc"}, // 8 chars get formatted
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPairingCode(tt.input)
			if result != tt.expected {
				t.Errorf("FormatPairingCode(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
