package main

import (
	"flag"
	"fmt"
	"os"

	homekitqr "github.com/kradalby/homekit-qr"
)

func main() {
	var (
		category    = flag.String("category", "switch", "HomeKit accessory category")
		pairingCode = flag.String("pairing-code", "", "8-digit pairing code (required)")
		setupID     = flag.String("setup-id", "", "Setup ID (optional)")
		flag_       = flag.Int("flag", 2, "Connection flag (1=NFC, 2=IP, 4=BLE, 8=WAC, can be combined)")
		output      = flag.String("output", "terminal", "Output format: terminal, png, uri")
		pngFile     = flag.String("png-file", "homekit-qr.png", "Output PNG file name")
		pngSize     = flag.Int("png-size", 256, "PNG size in pixels")
		list        = flag.Bool("list-categories", false, "List all available categories")
	)

	flag.Parse()

	// List categories if requested
	if *list {
		fmt.Println("Available HomeKit Categories:")
		fmt.Println("=============================")
		categories := homekitqr.AllCategories()
		for _, cat := range categories {
			id, _ := homekitqr.CategoryID(cat)
			fmt.Printf("  %-25s (ID: %d)\n", cat, id)
		}
		os.Exit(0)
	}

	// Validate pairing code
	if *pairingCode == "" {
		fmt.Fprintln(os.Stderr, "Error: --pairing-code is required")
		flag.Usage()
		os.Exit(1)
	}

	if !homekitqr.ValidatePairingCode(*pairingCode) {
		fmt.Fprintln(os.Stderr, "Error: pairing code must be exactly 8 digits")
		os.Exit(1)
	}

	// Validate and convert category
	cat := homekitqr.Category(*category)
	if !homekitqr.ValidCategory(cat) {
		fmt.Fprintf(os.Stderr, "Error: invalid category %q\n", *category)
		fmt.Fprintln(os.Stderr, "Use --list-categories to see available options")
		os.Exit(1)
	}

	// Create configuration
	config := homekitqr.QRCodeConfig{
		SetupURIConfig: homekitqr.SetupURIConfig{
			Category:    cat,
			Flag:        *flag_,
			PairingCode: *pairingCode,
			SetupID:     *setupID,
		},
		Size: *pngSize,
	}

	// Generate output based on format
	switch *output {
	case "terminal":
		result, err := homekitqr.GenerateQRCodeWithLabel(config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(result)

	case "png":
		pngBytes, err := homekitqr.GenerateQRPNG(config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating PNG: %v\n", err)
			os.Exit(1)
		}

		err = os.WriteFile(*pngFile, pngBytes, 0o644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing PNG file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("QR code saved to %s\n", *pngFile)

	case "uri":
		uri, err := homekitqr.ComposeSetupURI(config.SetupURIConfig)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating setup URI: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(uri)

	default:
		fmt.Fprintf(os.Stderr, "Error: invalid output format %q\n", *output)
		fmt.Fprintln(os.Stderr, "Valid formats: terminal, png, uri")
		os.Exit(1)
	}
}
