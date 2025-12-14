# Thai Baht Converter

A Go library for converting decimal values to Thai text with baht currency suffix. This project implements a clean, object-oriented design with comprehensive test coverage.

## Requirements

- Go 1.16 or higher
- Git (for cloning the repository)


### Step 1: Install Go

If you don't have Go installed, download and install it from [https://go.dev/dl/](https://go.dev/dl/)

Verify installation:
```bash
go version
```


### Step 2: Install Dependencies
Recommended
```bash
go mod download
```

Or simply run:
```bash
go mod tidy
```

This will download the required dependency: `github.com/shopspring/decimal`

## Running the Application

### Run the main program:

```bash
go run main.go
```

**Expected Output:**
```
1234
หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน
33333.75
สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์
```

### Build and run the executable:

```bash
go build -o thai-baht-converter main.go
./thai-baht-converter
```

On Windows:
```bash
go build -o thai-baht-converter.exe main.go
thai-baht-converter.exe
```

## Running Tests

### Run all tests:
```bash
go test ./converter -v
```

### Run tests with coverage:
```bash
go test ./converter -cover
```

### Run all tests in the project:
```bash
go test ./...
```

### Run benchmark tests:
```bash
go test ./converter -bench=.
```

## Project Structure

```
GoTest/
├── converter/
│   ├── thai_converter.go      # Main converter implementation
│   └── thai_converter_test.go  # Comprehensive test suite
├── main.go                      # Example usage (matches template)
├── go.mod                       # Go module file
├── go.sum                       # Dependency checksums
└── README.md                    # This file
```

## Usage

### Basic Usage (as per requirements)

The main function follows the template provided in the requirements:

```go
package main

import (
    "fmt"
    "github.com/shopspring/decimal"
    "thai-baht-converter/converter"
)

func main() {
    inputs := []decimal.Decimal{
        decimal.NewFromFloat(1234),
        decimal.NewFromFloat(33333.75),
    }

    thaiConverter := converter.NewThaiConverter()

    for _, input := range inputs {
        fmt.Println(input)
        result := thaiConverter.ConvertToThaiBaht(input)
        fmt.Println(result)
    }
}
```

### Using the Converter in Your Code

```go
import (
    "github.com/shopspring/decimal"
    "thai-baht-converter/converter"
)

// Create converter instance
thaiConverter := converter.NewThaiConverter()

// Convert decimal to Thai text
value := decimal.NewFromFloat(1234)
result := thaiConverter.ConvertToThaiBaht(value)
// Output: "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"
```

### Helper Functions (for different input types)

The library provides helper functions for various input types:

```go
// From string (recommended for large numbers)
result, err := converter.ConvertToThaiBahtFromString("123455454568357754")

// From int
result := converter.ConvertToThaiBahtFromInt(1234)

// From int64
result := converter.ConvertToThaiBahtFromInt64(1234567890)

// From float64
result := converter.ConvertToThaiBahtFromFloat64(33333.75)

// From any type
result, err := converter.ConvertToThaiBahtFromAny(anyValue)
```

## Examples

| Input | Output |
|-------|--------|
| 1234 | หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน |
| 33333.75 | สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์ |
| 0 | ศูนย์บาทถ้วน |
| 1 | หนึ่งบาทถ้วน |
| 11 | สิบเอ็ดบาทถ้วน |
| 100 | หนึ่งร้อยบาทถ้วน |
| 0.50 | ศูนย์บาทห้าสิบสตางค์ |
| 1000000 | หนึ่งล้านบาทถ้วน |



All tests pass successfully with comprehensive coverage.

## Integration into Services

This converter can be easily integrated into microservices or REST APIs:

```go
type PaymentService struct {
    converter *converter.ThaiConverter
}

func NewPaymentService() *PaymentService {
    return &PaymentService{
        converter: converter.NewThaiConverter(),
    }
}

func (s *PaymentService) GetReceiptText(amount decimal.Decimal) string {
    return s.converter.ConvertToThaiBaht(amount)
}
```

## Troubleshooting

### Issue: "go: cannot find module"
**Solution:** Make sure you're in the project root directory and run `go mod tidy`

### Issue: "command not found: go"
**Solution:** Install Go from [https://go.dev/dl/](https://go.dev/dl/) and ensure it's in your PATH

### Issue: Tests fail
**Solution:** Run `go mod download` to ensure all dependencies are installed
