package main

import (
	"fmt"
	"os"

	homekitqr "github.com/kradalby/homekit-qr"
)

func main() {
	// Example configuration for a HomeKit switch
	config := homekitqr.QRCodeConfig{
		SetupURIConfig: homekitqr.SetupURIConfig{
			Category:    homekitqr.CategorySwitch,
			Flag:        2, // IP connection
			PairingCode: "84131633",
			SetupID:     "3QYT",
		},
	}

	// Generate and print QR code with label
	output, err := homekitqr.GenerateQRCodeWithLabel(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(output)
}
