package homekitqr

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

var (
	// ErrInvalidPairingCode indicates the pairing code is not valid
	ErrInvalidPairingCode = errors.New("pairing code must be exactly 8 digits")
	// ErrInvalidCategory indicates the category is not valid
	ErrInvalidCategory = errors.New("invalid HomeKit category")
	// ErrInvalidFlag indicates the flag value is out of range
	ErrInvalidFlag = errors.New("flag must be between 0 and 15")
)

// SetupURIConfig contains the configuration for generating a setup URI
type SetupURIConfig struct {
	Category    Category
	Flag        int    // Connection flags: 1=NFC, 2=IP, 4=BLE, 8=WAC
	PairingCode string // 8-digit pairing code
	SetupID     string // Setup ID (optional)
	Version     int    // Version (default: 0)
	Reserved    int    // Reserved bits (default: 0)
}

// ComposeSetupURI generates a HomeKit setup URI from the given configuration
// The URI format is X-HM://<9-char-base36-payload><setupID>
// Reference: https://github.com/maximkulkin/esp-homekit/blob/master/tools/gen_qrcode
func ComposeSetupURI(config SetupURIConfig) (string, error) {
	// Validate pairing code
	if !ValidatePairingCode(config.PairingCode) {
		return "", ErrInvalidPairingCode
	}

	// Validate category
	categoryID, ok := CategoryID(config.Category)
	if !ok {
		return "", ErrInvalidCategory
	}

	// Validate flag
	if config.Flag < 0 || config.Flag > 15 {
		return "", ErrInvalidFlag
	}

	// Parse pairing code as integer
	password, err := strconv.Atoi(config.PairingCode)
	if err != nil {
		return "", fmt.Errorf("invalid pairing code: %w", err)
	}

	// Build the payload according to HomeKit specification
	// The payload is constructed by bit-shifting and OR-ing the following fields:
	// - version (3 bits)
	// - reserved (4 bits)
	// - category (8 bits)
	// - flag (4 bits)
	// - password (27 bits)

	payload := int64(0)

	// Add version (3 bits)
	payload |= int64(config.Version & 0x7)

	// Shift and add reserved (4 bits)
	payload <<= 4
	payload |= int64(config.Reserved & 0xf)

	// Shift and add category (8 bits)
	payload <<= 8
	payload |= int64(categoryID & 0xff)

	// Shift and add flag (4 bits)
	payload <<= 4
	payload |= int64(config.Flag & 0xf)

	// Shift and add password (27 bits)
	// Use big.Int for the final shift to handle large numbers
	payloadBig := big.NewInt(payload)
	payloadBig.Lsh(payloadBig, 27)

	passwordBig := big.NewInt(int64(password & 0x7fffffff))
	payloadBig.Or(payloadBig, passwordBig)

	// Convert to base36 uppercase, padded to 9 characters
	payloadBase36 := strings.ToUpper(payloadBig.Text(36))
	if len(payloadBase36) < 9 {
		payloadBase36 = strings.Repeat("0", 9-len(payloadBase36)) + payloadBase36
	}

	return fmt.Sprintf("X-HM://%s%s", payloadBase36, config.SetupID), nil
}

// ValidatePairingCode checks if a pairing code is valid (exactly 8 digits)
func ValidatePairingCode(code string) bool {
	if len(code) != 8 {
		return false
	}

	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

// FormatPairingCode formats a pairing code with dashes (XXX-XX-XXX)
func FormatPairingCode(code string) string {
	if len(code) != 8 {
		return code
	}
	return fmt.Sprintf("%s-%s-%s", code[0:3], code[3:5], code[5:8])
}
