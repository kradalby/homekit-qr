package homekitqr

import (
	"fmt"
	"strings"

	"github.com/skip2/go-qrcode"
)

// QRCodeConfig contains configuration for generating QR codes
type QRCodeConfig struct {
	SetupURIConfig
	Size int // Size in pixels for image output (default: 256)
}

// GenerateQRTerminal generates an ASCII QR code for terminal display
func GenerateQRTerminal(config QRCodeConfig) (string, error) {
	setupURI, err := ComposeSetupURI(config.SetupURIConfig)
	if err != nil {
		return "", err
	}

	// Generate QR code
	qr, err := qrcode.New(setupURI, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Convert to terminal string
	return qr.ToSmallString(false), nil
}

// GenerateQRPNG generates a PNG QR code as bytes
func GenerateQRPNG(config QRCodeConfig) ([]byte, error) {
	setupURI, err := ComposeSetupURI(config.SetupURIConfig)
	if err != nil {
		return nil, err
	}

	size := config.Size
	if size == 0 {
		size = 256
	}

	// Generate PNG bytes
	png, err := qrcode.Encode(setupURI, qrcode.Medium, size)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PNG QR code: %w", err)
	}

	return png, nil
}

// GenerateQRCodeWithLabel generates a terminal QR code with a formatted label
// showing the pairing code
func GenerateQRCodeWithLabel(config QRCodeConfig) (string, error) {
	qrString, err := GenerateQRTerminal(config)
	if err != nil {
		return "", err
	}

	var sb strings.Builder

	// Add header
	sb.WriteString("\n╔══════════════════════════════════╗\n")
	sb.WriteString("║   HomeKit QR Code for Pairing    ║\n")
	sb.WriteString("╚══════════════════════════════════╝\n\n")

	// Add QR code
	sb.WriteString(qrString)
	sb.WriteString("\n")

	// Add pairing code with formatting
	formattedCode := FormatPairingCode(config.PairingCode)
	sb.WriteString("╔══════════════════════════════════╗\n")
	sb.WriteString(fmt.Sprintf("║     Pairing Code: %s      ║\n", formattedCode))
	sb.WriteString("╚══════════════════════════════════╝\n")

	// Add category and setup info
	sb.WriteString(fmt.Sprintf("\nCategory: %s\n", config.Category))

	flagStr := flagToString(config.Flag)
	sb.WriteString(fmt.Sprintf("Connection: %s\n", flagStr))

	if config.SetupID != "" {
		sb.WriteString(fmt.Sprintf("Setup ID: %s\n", config.SetupID))
	}

	setupURI, _ := ComposeSetupURI(config.SetupURIConfig)
	sb.WriteString(fmt.Sprintf("\nSetup URI: %s\n", setupURI))

	return sb.String(), nil
}

// flagToString converts flag bits to human-readable string
func flagToString(flag int) string {
	var flags []string

	if flag&1 != 0 {
		flags = append(flags, "NFC")
	}
	if flag&2 != 0 {
		flags = append(flags, "IP")
	}
	if flag&4 != 0 {
		flags = append(flags, "BLE")
	}
	if flag&8 != 0 {
		flags = append(flags, "WAC")
	}

	if len(flags) == 0 {
		return "None"
	}

	return strings.Join(flags, ", ")
}
