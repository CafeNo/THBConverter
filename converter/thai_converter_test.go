package converter

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestThaiConverter_ConvertToThaiBaht(t *testing.T) {
	converter := NewThaiConverter()

	tests := []struct {
		name     string
		input    decimal.Decimal
		expected string
	}{
		{
			name:     "Zero value",
			input:    decimal.NewFromInt(0),
			expected: "ศูนย์บาทถ้วน",
		},
		{
			name:     "Single digit - 1",
			input:    decimal.NewFromInt(1),
			expected: "หนึ่งบาทถ้วน",
		},
		{
			name:     "Single digit - 5",
			input:    decimal.NewFromInt(5),
			expected: "ห้าบาทถ้วน",
		},
		{
			name:     "Single digit - 9",
			input:    decimal.NewFromInt(9),
			expected: "เก้าบาทถ้วน",
		},
		{
			name:     "Tens - 10",
			input:    decimal.NewFromInt(10),
			expected: "สิบบาทถ้วน",
		},
		{
			name:     "Tens - 11",
			input:    decimal.NewFromInt(11),
			expected: "สิบเอ็ดบาทถ้วน",
		},
		{
			name:     "Tens - 31",
			input:    decimal.NewFromInt(31),
			expected: "สามสิบเอ็ดบาทถ้วน",
		},
		{
			name:     "Tens - 20",
			input:    decimal.NewFromInt(20),
			expected: "ยี่สิบบาทถ้วน",
		},
		{
			name:     "Tens - 21",
			input:    decimal.NewFromInt(21),
			expected: "ยี่สิบเอ็ดบาทถ้วน",
		},
		{
			name:     "Tens - 25",
			input:    decimal.NewFromInt(25),
			expected: "ยี่สิบห้าบาทถ้วน",
		},
		{
			name:     "Tens - 99",
			input:    decimal.NewFromInt(99),
			expected: "เก้าสิบเก้าบาทถ้วน",
		},
		{
			name:     "Hundreds - 100",
			input:    decimal.NewFromInt(100),
			expected: "หนึ่งร้อยบาทถ้วน",
		},
		{
			name:     "Hundreds - 101",
			input:    decimal.NewFromInt(101),
			expected: "หนึ่งร้อยเอ็ดบาทถ้วน",
		},
		{
			name:     "Hundreds - 111",
			input:    decimal.NewFromInt(111),
			expected: "หนึ่งร้อยสิบเอ็ดบาทถ้วน",
		},
		{
			name:     "Hundreds - 200",
			input:    decimal.NewFromInt(200),
			expected: "สองร้อยบาทถ้วน",
		},
		{
			name:     "Hundreds - 250",
			input:    decimal.NewFromInt(250),
			expected: "สองร้อยห้าสิบบาทถ้วน",
		},
		{
			name:     "Hundreds - 999",
			input:    decimal.NewFromInt(999),
			expected: "เก้าร้อยเก้าสิบเก้าบาทถ้วน",
		},
		{
			name:     "Thousands - 1000",
			input:    decimal.NewFromInt(1000),
			expected: "หนึ่งพันบาทถ้วน",
		},
		{
			name:     "Thousands - 1234",
			input:    decimal.NewFromInt(1234),
			expected: "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
		},
		{
			name:     "Thousands - 2000",
			input:    decimal.NewFromInt(2000),
			expected: "สองพันบาทถ้วน",
		},
		{
			name:     "Thousands - 9999",
			input:    decimal.NewFromInt(9999),
			expected: "เก้าพันเก้าร้อยเก้าสิบเก้าบาทถ้วน",
		},
		{
			name:     "Ten thousands - 10000",
			input:    decimal.NewFromInt(10000),
			expected: "หนึ่งหมื่นบาทถ้วน",
		},
		{
			name:     "Ten thousands - 12345",
			input:    decimal.NewFromInt(12345),
			expected: "หนึ่งหมื่นสองพันสามร้อยสี่สิบห้าบาทถ้วน",
		},
		{
			name:     "Ten thousands - 33333",
			input:    decimal.NewFromInt(33333),
			expected: "สามหมื่นสามพันสามร้อยสามสิบสามบาทถ้วน",
		},
		{
			name:     "Hundred thousands - 100000",
			input:    decimal.NewFromInt(100000),
			expected: "หนึ่งแสนบาทถ้วน",
		},
		{
			name:     "Hundred thousands - 123456",
			input:    decimal.NewFromInt(123456),
			expected: "หนึ่งแสนสองหมื่นสามพันสี่ร้อยห้าสิบหกบาทถ้วน",
		},
		{
			name:     "Millions - 1000000",
			input:    decimal.NewFromInt(1000000),
			expected: "หนึ่งล้านบาทถ้วน",
		},
		{
			name:     "Millions - 1234567",
			input:    decimal.NewFromInt(1234567),
			expected: "หนึ่งล้านสองแสนสามหมื่นสี่พันห้าร้อยหกสิบเจ็ดบาทถ้วน",
		},
		{
			name:     "Large number - 9999999",
			input:    decimal.NewFromInt(9999999),
			expected: "เก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าบาทถ้วน",
		},
		{
			name:     "Decimal - 0.25",
			input:    decimal.NewFromFloat(0.25),
			expected: "ศูนย์บาทยี่สิบห้าสตางค์",
		},
		{
			name:     "Decimal - 0.50",
			input:    decimal.NewFromFloat(0.50),
			expected: "ศูนย์บาทห้าสิบสตางค์",
		},
		{
			name:     "Decimal - 1.01",
			input:    decimal.NewFromFloat(1.01),
			expected: "หนึ่งบาทหนึ่งสตางค์",
		},
		{
			name:     "Decimal - 1.10",
			input:    decimal.NewFromFloat(1.10),
			expected: "หนึ่งบาทสิบสตางค์",
		},
		{
			name:     "Decimal - 10.25",
			input:    decimal.NewFromFloat(10.25),
			expected: "สิบบาทยี่สิบห้าสตางค์",
		},
		{
			name:     "Decimal - 123.45",
			input:    decimal.NewFromFloat(123.45),
			expected: "หนึ่งร้อยยี่สิบสามบาทสี่สิบห้าสตางค์",
		},
		{
			name:     "Decimal - 33333.75",
			input:    decimal.NewFromFloat(33333.75),
			expected: "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์",
		},
		{
			name:     "Decimal - 1000.99",
			input:    decimal.NewFromFloat(1000.99),
			expected: "หนึ่งพันบาทเก้าสิบเก้าสตางค์",
		},
		{
			name:     "Decimal - 0.01",
			input:    decimal.NewFromFloat(0.01),
			expected: "ศูนย์บาทหนึ่งสตางค์",
		},
		{
			name:     "Decimal - 0.99",
			input:    decimal.NewFromFloat(0.99),
			expected: "ศูนย์บาทเก้าสิบเก้าสตางค์",
		},
		{
			name:     "Decimal with rounding - 123.999",
			input:    decimal.NewFromFloat(123.999),
			expected: "หนึ่งร้อยยี่สิบสามบาทเก้าสิบเก้าสตางค์",
		},
		{
			name:     "Decimal - 500000.50",
			input:    decimal.NewFromFloat(500000.50),
			expected: "ห้าแสนบาทห้าสิบสตางค์",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.ConvertToThaiBaht(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertToThaiBaht() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestThaiConverter_EdgeCases(t *testing.T) {
	converter := NewThaiConverter()

	tests := []struct {
		name     string
		input    decimal.Decimal
		expected string
	}{
		{
			name:     "Large number with decimal",
			input:    decimal.NewFromFloat(1234567.89),
			expected: "หนึ่งล้านสองแสนสามหมื่นสี่พันห้าร้อยหกสิบเจ็ดบาทแปดสิบเก้าสตางค์",
		},
		{
			name:     "Number ending with 1 after tens - 101",
			input:    decimal.NewFromInt(101),
			expected: "หนึ่งร้อยเอ็ดบาทถ้วน",
		},
		{
			name:     "Number ending with 1 after tens - 1001",
			input:    decimal.NewFromInt(1001),
			expected: "หนึ่งพันเอ็ดบาทถ้วน",
		},
		{
			name:     "Number ending with 1 after tens - 10001",
			input:    decimal.NewFromInt(10001),
			expected: "หนึ่งหมื่นเอ็ดบาทถ้วน",
		},
		{
			name:     "Decimal with 1 satang",
			input:    decimal.NewFromFloat(0.01),
			expected: "ศูนย์บาทหนึ่งสตางค์",
		},
		{
			name:     "Decimal with 11 satang",
			input:    decimal.NewFromFloat(0.11),
			expected: "ศูนย์บาทสิบเอ็ดสตางค์",
		},
		{
			name:     "Decimal with 21 satang",
			input:    decimal.NewFromFloat(0.21),
			expected: "ศูนย์บาทยี่สิบเอ็ดสตางค์",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.ConvertToThaiBaht(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertToThaiBaht() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConvertToThaiBahtStatic(t *testing.T) {
	tests := []struct {
		name     string
		input    decimal.Decimal
		expected string
	}{
		{
			name:     "Static function test - 100",
			input:    decimal.NewFromInt(100),
			expected: "หนึ่งร้อยบาทถ้วน",
		},
		{
			name:     "Static function test - 50.25",
			input:    decimal.NewFromFloat(50.25),
			expected: "ห้าสิบบาทยี่สิบห้าสตางค์",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertToThaiBahtStatic(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertToThaiBahtStatic() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestThaiConverter_ExtremelyLargeNumbers(t *testing.T) {
	converter := NewThaiConverter()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "10 trillion - 10 ล้านล้าน",
			input:    "10000000000000",
			expected: "สิบล้านล้านบาทถ้วน",
		},
		{
			name:     "100 trillion - 100 ล้านล้าน",
			input:    "100000000000000",
			expected: "หนึ่งร้อยล้านล้านบาทถ้วน",
		},
		{
			name:     "5 quintillion - 5 ล้านล้านล้าน",
			input:    "5000000000000000000",
			expected: "ห้าล้านล้านล้านบาทถ้วน",
		},
		{
			name:     "123 quintillion - 123 ล้านล้านล้าน",
			input:    "123000000000000000000",
			expected: "หนึ่งร้อยยี่สิบสามล้านล้านล้านบาทถ้วน",
		},
		{
			name:     "Large number with remainder - 3542210000010",
			input:    "3542210000010",
			expected: "สามล้านห้าแสนสี่หมื่นสองพันสองร้อยสิบล้านสิบบาทถ้วน",
		},
		{
			name:     "Very large with decimal - 1000000000000.50",
			input:    "1000000000000.50",
			expected: "หนึ่งล้านล้านบาทห้าสิบสตางค์",
		},
		{
			name:     "Extreme case - 999999999999999999",
			input:    "999999999999999999",
			expected: "เก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าบาทถ้วน",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := decimal.NewFromString(tt.input)
			if err != nil {
				t.Fatalf("Failed to parse input: %v", err)
			}
			result := converter.ConvertToThaiBaht(input)
			if result != tt.expected {
				t.Errorf("ConvertToThaiBaht() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func BenchmarkConvertToThaiBaht(b *testing.B) {
	converter := NewThaiConverter()
	value := decimal.NewFromFloat(33333.75)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		converter.ConvertToThaiBaht(value)
	}
}

func BenchmarkConvertToThaiBahtExtremelyLarge(b *testing.B) {
	converter := NewThaiConverter()
	value, _ := decimal.NewFromString("5000000000000000000")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		converter.ConvertToThaiBaht(value)
	}
}

func TestConvertToThaiBahtFromString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		expectError bool
	}{
		{
			name:        "Valid large number string",
			input:       "123455454568357754",
			expected:    "หนึ่งแสนสองหมื่นสามพันสี่ร้อยห้าสิบห้าล้านสี่แสนห้าหมื่นสี่พันห้าร้อยหกสิบแปดล้านสามแสนห้าหมื่นเจ็ดพันเจ็ดร้อยห้าสิบสี่บาทถ้วน",
			expectError: false,
		},
		{
			name:        "Valid decimal string",
			input:       "33333.75",
			expected:    "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์",
			expectError: false,
		},
		{
			name:        "Invalid string",
			input:       "abc",
			expected:    "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ConvertToThaiBahtFromString(tt.input)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("ConvertToThaiBahtFromString() = %v, want %v", result, tt.expected)
				}
			}
		})
	}
}

func TestConvertToThaiBahtFromInt(t *testing.T) {
	result := ConvertToThaiBahtFromInt(1234)
	expected := "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"
	if result != expected {
		t.Errorf("ConvertToThaiBahtFromInt() = %v, want %v", result, expected)
	}
}

func TestConvertToThaiBahtFromInt64(t *testing.T) {
	result := ConvertToThaiBahtFromInt64(1234)
	expected := "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"
	if result != expected {
		t.Errorf("ConvertToThaiBahtFromInt64() = %v, want %v", result, expected)
	}
}

func TestConvertToThaiBahtFromFloat64(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected string
	}{
		{
			name:     "Small number",
			input:    33333.75,
			expected: "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์",
		},
		{
			name:     "Integer",
			input:    1234,
			expected: "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertToThaiBahtFromFloat64(tt.input)
			if result != tt.expected {
				t.Errorf("ConvertToThaiBahtFromFloat64() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestConvertToThaiBahtFromAny(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		expected    string
		expectError bool
	}{
		{
			name:        "String input",
			input:       "1234",
			expected:    "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
			expectError: false,
		},
		{
			name:        "Int input",
			input:       1234,
			expected:    "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
			expectError: false,
		},
		{
			name:        "Int64 input",
			input:       int64(1234),
			expected:    "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
			expectError: false,
		},
		{
			name:        "Float64 input",
			input:       33333.75,
			expected:    "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์",
			expectError: false,
		},
		{
			name:        "Decimal input",
			input:       decimal.NewFromInt(1234),
			expected:    "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
			expectError: false,
		},
		{
			name:        "Unsupported type",
			input:       []int{1, 2, 3},
			expected:    "",
			expectError: true,
		},
		{
			name:        "Large number string",
			input:       "123455454568357754",
			expected:    "หนึ่งแสนสองหมื่นสามพันสี่ร้อยห้าสิบห้าล้านสี่แสนห้าหมื่นสี่พันห้าร้อยหกสิบแปดล้านสามแสนห้าหมื่นเจ็ดพันเจ็ดร้อยห้าสิบสี่บาทถ้วน",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ConvertToThaiBahtFromAny(tt.input)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("ConvertToThaiBahtFromAny() = %v, want %v", result, tt.expected)
				}
			}
		})
	}
}

