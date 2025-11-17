package homekitqr

import (
	"strings"
	"testing"
)

func TestGenerateQRTerminal(t *testing.T) {
	tests := []struct {
		name        string
		config      QRCodeConfig
		expectError bool
	}{
		{
			name: "valid switch configuration",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "84131633",
					SetupID:     "3QYT",
				},
			},
			expectError: false,
		},
		{
			name: "valid lightbulb configuration",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategoryLightbulb,
					Flag:        2,
					PairingCode: "12345678",
					SetupID:     "",
				},
			},
			expectError: false,
		},
		{
			name: "invalid pairing code",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "123",
					SetupID:     "",
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GenerateQRTerminal(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("GenerateQRTerminal() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("GenerateQRTerminal() unexpected error: %v", err)
				return
			}

			if result == "" {
				t.Errorf("GenerateQRTerminal() returned empty string")
			}

			// QR code should contain blocks
			if !strings.Contains(result, "█") && !strings.Contains(result, "▀") {
				t.Errorf("GenerateQRTerminal() output doesn't look like a QR code")
			}
		})
	}
}

func TestGenerateQRPNG(t *testing.T) {
	tests := []struct {
		name        string
		config      QRCodeConfig
		expectError bool
		minSize     int
	}{
		{
			name: "valid configuration with default size",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "84131633",
					SetupID:     "3QYT",
				},
				Size: 0, // Should use default 256
			},
			expectError: false,
			minSize:     300, // PNG should be at least 300 bytes
		},
		{
			name: "valid configuration with custom size",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "84131633",
					SetupID:     "3QYT",
				},
				Size: 512,
			},
			expectError: false,
			minSize:     400,
		},
		{
			name: "invalid pairing code",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "invalid",
					SetupID:     "",
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GenerateQRPNG(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("GenerateQRPNG() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("GenerateQRPNG() unexpected error: %v", err)
				return
			}

			if len(result) == 0 {
				t.Errorf("GenerateQRPNG() returned empty bytes")
			}

			if len(result) < tt.minSize {
				t.Errorf("GenerateQRPNG() returned %d bytes, expected at least %d", len(result), tt.minSize)
			}

			// Check PNG header
			if len(result) < 8 || result[0] != 0x89 || result[1] != 'P' || result[2] != 'N' || result[3] != 'G' {
				t.Errorf("GenerateQRPNG() did not return valid PNG data")
			}
		})
	}
}

func TestGenerateQRCodeWithLabel(t *testing.T) {
	tests := []struct {
		name        string
		config      QRCodeConfig
		expectError bool
		checkString []string // Strings that should be in the output
	}{
		{
			name: "valid configuration",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        2,
					PairingCode: "84131633",
					SetupID:     "3QYT",
				},
			},
			expectError: false,
			checkString: []string{
				"HomeKit QR Code",
				"841-31-633",
				"switch",
				"IP",
				"Setup ID: 3QYT",
				"X-HM://0081YCYEP3QYT",
			},
		},
		{
			name: "BLE connection",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategoryLightbulb,
					Flag:        4,
					PairingCode: "12345678",
					SetupID:     "",
				},
			},
			expectError: false,
			checkString: []string{
				"HomeKit QR Code",
				"123-45-678",
				"lightbulb",
				"BLE",
			},
		},
		{
			name: "multiple connection flags",
			config: QRCodeConfig{
				SetupURIConfig: SetupURIConfig{
					Category:    CategorySwitch,
					Flag:        10, // IP (2) + WAC (8)
					PairingCode: "84131633",
					SetupID:     "",
				},
			},
			expectError: false,
			checkString: []string{
				"IP",
				"WAC",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GenerateQRCodeWithLabel(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("GenerateQRCodeWithLabel() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("GenerateQRCodeWithLabel() unexpected error: %v", err)
				return
			}

			if result == "" {
				t.Errorf("GenerateQRCodeWithLabel() returned empty string")
			}

			// Check that all expected strings are present
			for _, expected := range tt.checkString {
				if !strings.Contains(result, expected) {
					t.Errorf("GenerateQRCodeWithLabel() output missing expected string %q", expected)
				}
			}
		})
	}
}

func TestFlagToString(t *testing.T) {
	tests := []struct {
		name     string
		flag     int
		expected string
	}{
		{"no flags", 0, "None"},
		{"NFC only", 1, "NFC"},
		{"IP only", 2, "IP"},
		{"BLE only", 4, "BLE"},
		{"WAC only", 8, "WAC"},
		{"IP and BLE", 6, "IP, BLE"},
		{"IP and WAC", 10, "IP, WAC"},
		{"all flags", 15, "NFC, IP, BLE, WAC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := flagToString(tt.flag)
			if result != tt.expected {
				t.Errorf("flagToString(%d) = %q, want %q", tt.flag, result, tt.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkGenerateQRTerminal(b *testing.B) {
	config := QRCodeConfig{
		SetupURIConfig: SetupURIConfig{
			Category:    CategorySwitch,
			Flag:        2,
			PairingCode: "84131633",
			SetupID:     "3QYT",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = GenerateQRTerminal(config)
	}
}

func BenchmarkGenerateQRPNG(b *testing.B) {
	config := QRCodeConfig{
		SetupURIConfig: SetupURIConfig{
			Category:    CategorySwitch,
			Flag:        2,
			PairingCode: "84131633",
			SetupID:     "3QYT",
		},
		Size: 256,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = GenerateQRPNG(config)
	}
}
