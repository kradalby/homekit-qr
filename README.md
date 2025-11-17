# HomeKit QR Code Generator for Go

> This is a "vibe code" (spiritual port) of the TypeScript [homekit-code](https://github.com/simongolms/homekit-code) library, reimagined for Go with a focus on terminal usage. The core setup URI encoding algorithm follows the same HomeKit specification based on the [esp-homekit](https://github.com/maximkulkin/esp-homekit) implementation.

A Go library for generating HomeKit pairing QR codes, designed primarily for terminal output.

[![Go Reference](https://pkg.go.dev/badge/github.com/kradalby/homekit-qr.svg)](https://pkg.go.dev/github.com/kradalby/homekit-qr)

## Features

- Terminal ASCII QR codes for console display
- PNG image output
- All 31 HomeKit accessory categories
- Validates pairing codes
- Minimal dependencies

## Installation

```bash
go get github.com/kradalby/homekit-qr
```

## Quick Start

```go
package main

import (
    "fmt"
    homekitqr "github.com/kradalby/homekit-qr"
)

func main() {
    config := homekitqr.QRCodeConfig{
        SetupURIConfig: homekitqr.SetupURIConfig{
            Category:    homekitqr.CategorySwitch,
            Flag:        2, // IP connection
            PairingCode: "84131633",
            SetupID:     "3QYT",
        },
    }

    // Generate QR code with label for terminal display
    output, err := homekitqr.GenerateQRCodeWithLabel(config)
    if err != nil {
        panic(err)
    }

    fmt.Print(output)
}
```

Output:
```
╔══════════════════════════════════╗
║   HomeKit QR Code for Pairing    ║
╚══════════════════════════════════╝

█████████████████████████████
█████████████████████████████
████ ▄▄▄▄▄ █▀█ █▄█ ▄▄▄▄▄ ████
████ █   █ █▀▀▀█ █ █   █ ████
████ █▄▄▄█ █▀ █▀▄█ █▄▄▄█ ████
████▄▄▄▄▄▄▄█▄▀ ▀▄█▄▄▄▄▄▄▄████
████  ▀▄ █▄▄ ▄█▀▄▄█▀▄█▄▀▄████
████▄▄  ▀▄▄▄▀██▄█  ▀▄  █▄████
████▀  ▀▄ ▄ █▀▀ █▀ ▀▄▄ ▄▀████
████▄██▄▄▄▄▄ ▀▄██ ▄▄▄ █▀█████
████ ▄▄▄▄▄ █▄▄  ▄ █▄█ ▄▄▄████
████ █   █ █  ▄▀█▄▄▄▄▀█▄▀████
████ █▄▄▄█ █ ▄█▀██ ▄▄▄▀██████
████▄▄▄▄▄▄▄█▄████▄█▄▄▄██▄████
█████████████████████████████
█████████████████████████████

╔══════════════════════════════════╗
║     Pairing Code: 841-31-633      ║
╚══════════════════════════════════╝

Category: switch
Connection: IP
Setup ID: 3QYT

Setup URI: X-HM://0081YCYEP3QYT
```

## Usage

### Generate Terminal QR Code

```go
// Simple QR code without label
qrCode, err := homekitqr.GenerateQRTerminal(config)
if err != nil {
    log.Fatal(err)
}
fmt.Println(qrCode)
```

### Generate PNG Image

```go
config := homekitqr.QRCodeConfig{
    SetupURIConfig: homekitqr.SetupURIConfig{
        Category:    homekitqr.CategoryLightbulb,
        Flag:        2,
        PairingCode: "12345678",
        SetupID:     "",
    },
    Size: 512, // PNG size in pixels (default: 256)
}

pngBytes, err := homekitqr.GenerateQRPNG(config)
if err != nil {
    log.Fatal(err)
}

// Save to file
err = os.WriteFile("homekit-qr.png", pngBytes, 0644)
```

### Generate Setup URI Only

```go
uri, err := homekitqr.ComposeSetupURI(homekitqr.SetupURIConfig{
    Category:    homekitqr.CategorySwitch,
    Flag:        2,
    PairingCode: "84131633",
    SetupID:     "3QYT",
})
// Returns: X-HM://0081YCYEP3QYT
```

### Validate Pairing Code

```go
valid := homekitqr.ValidatePairingCode("84131633") // true
valid = homekitqr.ValidatePairingCode("123")       // false
```

### Format Pairing Code

```go
formatted := homekitqr.FormatPairingCode("84131633")
// Returns: "841-31-633"
```

## Configuration

### SetupURIConfig

| Field | Type | Description | Required |
|-------|------|-------------|----------|
| `Category` | `Category` | HomeKit accessory category | Yes |
| `Flag` | `int` | Connection flags (see below) | Yes |
| `PairingCode` | `string` | 8-digit pairing code | Yes |
| `SetupID` | `string` | Setup ID (optional) | No |
| `Version` | `int` | Protocol version (default: 0) | No |
| `Reserved` | `int` | Reserved bits (default: 0) | No |

### Connection Flags

Flags can be combined using bitwise OR:

| Flag | Value | Description |
|------|-------|-------------|
| NFC | 1 | Near Field Communication |
| IP | 2 | IP/Wi-Fi connection |
| BLE | 4 | Bluetooth Low Energy |
| WAC | 8 | Wireless Accessory Configuration |

Examples:
- IP only: `Flag: 2`
- BLE only: `Flag: 4`
- IP + WAC: `Flag: 10` (2 + 8)
- IP + BLE: `Flag: 6` (2 + 4)

## HomeKit Categories

The library supports all 31 HomeKit accessory categories:

```go
homekitqr.CategoryOther
homekitqr.CategoryBridge
homekitqr.CategoryFan
homekitqr.CategoryGarage
homekitqr.CategoryLightbulb
homekitqr.CategoryDoorLock
homekitqr.CategoryOutlet
homekitqr.CategorySwitch
homekitqr.CategoryThermostat
homekitqr.CategorySensor
homekitqr.CategorySecuritySystem
homekitqr.CategoryDoor
homekitqr.CategoryWindow
homekitqr.CategoryWindowCovering
homekitqr.CategoryProgrammableSwitch
homekitqr.CategoryRangeExtender
homekitqr.CategoryIPCamera
homekitqr.CategoryVideoDoorBell
homekitqr.CategoryAirPurifier
homekitqr.CategoryHeater
homekitqr.CategoryAirConditioner
homekitqr.CategoryHumidifier
homekitqr.CategoryDehumidifier
homekitqr.CategoryAppleTV
homekitqr.CategorySpeaker
homekitqr.CategoryAirport
homekitqr.CategorySprinkler
homekitqr.CategoryFaucet
homekitqr.CategoryShowerHead
homekitqr.CategoryTelevision
homekitqr.CategoryTargetController
```

## API Reference

### Core Functions

#### `ComposeSetupURI(config SetupURIConfig) (string, error)`
Generates a HomeKit setup URI from the configuration.

#### `ValidatePairingCode(code string) bool`
Validates that a pairing code is exactly 8 digits.

#### `FormatPairingCode(code string) string`
Formats a pairing code with dashes (XXX-XX-XXX).

### QR Code Functions

#### `GenerateQRTerminal(config QRCodeConfig) (string, error)`
Generates an ASCII QR code for terminal display.

#### `GenerateQRCodeWithLabel(config QRCodeConfig) (string, error)`
Generates a formatted terminal QR code with pairing information.

#### `GenerateQRPNG(config QRCodeConfig) ([]byte, error)`
Generates a PNG QR code as bytes.

### Category Functions

#### `CategoryID(category Category) (int, bool)`
Returns the numeric ID for a category.

#### `ValidCategory(category Category) bool`
Checks if a category is valid.

#### `AllCategories() []Category`
Returns a list of all valid categories.

## Testing

The library includes comprehensive tests:

```bash
# Run all tests
go test -v

# Run with coverage
go test -cover

# Run benchmarks
go test -bench=.
```

## Examples

See the [examples](examples/) directory for more usage examples:

- [simple](examples/simple/main.go) - Basic QR code generation

## How It Works

The library generates HomeKit-compliant setup URIs according to the HomeKit specification:

1. **Payload Construction**: Combines version, reserved bits, category ID, connection flags, and pairing code into a binary payload
2. **Base36 Encoding**: Converts the payload to base36 (uppercase), padded to 9 characters
3. **URI Format**: Constructs the final URI as `X-HM://<payload><setupID>`
4. **QR Code Generation**: Encodes the URI into a scannable QR code

The setup payload format:
```
[3 bits: version][4 bits: reserved][8 bits: category][4 bits: flag][27 bits: password]
```

## References

- [HomeKit Accessory Protocol Specification](https://developer.apple.com/homekit/)
- [ESP HomeKit Implementation](https://github.com/maximkulkin/esp-homekit)
- [HomeKit Accessory Simulator](https://developer.apple.com/documentation/homekit/testing_your_app_with_the_homekit_accessory_simulator)

## License

MIT License - see LICENSE file for details