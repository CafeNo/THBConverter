package converter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// ThaiConverter handles conversion of decimal values to Thai text
type ThaiConverter struct {
	numberMap map[int]string
	unitMap   map[int]string
}

// NewThaiConverter creates a new instance of ThaiConverter
func NewThaiConverter() *ThaiConverter {
	return &ThaiConverter{
		numberMap: map[int]string{
			0: "ศูนย์",
			1: "หนึ่ง",
			2: "สอง",
			3: "สาม",
			4: "สี่",
			5: "ห้า",
			6: "หก",
			7: "เจ็ด",
			8: "แปด",
			9: "เก้า",
		},
		unitMap: map[int]string{
			1:   "",
			10:  "สิบ",
			100: "ร้อย",
		},
	}
}

// ConvertToThaiBaht converts a decimal value to Thai text with baht currency suffix
func (tc *ThaiConverter) ConvertToThaiBaht(value decimal.Decimal) string {
	integerPart := value.Truncate(0)
	fractionalPart := value.Sub(integerPart)

	integerText := tc.convertIntegerToThaiDecimal(integerPart)
	result := integerText + "บาท"

	if fractionalPart.IsZero() {
		result += "ถ้วน"
	} else {
		satangDecimal := fractionalPart.Mul(decimal.NewFromInt(100)).Truncate(0)
		if !satangDecimal.IsZero() {
			satangText := tc.convertIntegerToThaiDecimal(satangDecimal)
			result += satangText + "สตางค์"
		}
	}

	return result
}

func (tc *ThaiConverter) convertIntegerToThaiDecimal(num decimal.Decimal) string {
	if num.IsZero() {
		return tc.numberMap[0]
	}

	million := decimal.NewFromInt(1000000)
	if num.GreaterThanOrEqual(million) {
		millions := num.Div(million).Truncate(0)
		remainder := num.Sub(millions.Mul(million))

		var parts []string

		if !millions.IsZero() {
			millionsText := tc.convertIntegerToThaiDecimal(millions)
			parts = append(parts, millionsText)
			parts = append(parts, "ล้าน")
		}

		if !remainder.IsZero() {
			remainderInt := remainder.IntPart()
			if remainderInt >= 0 && remainderInt < 1000000 {
				remainderText := tc.convertIntegerToThai(remainderInt)
				parts = append(parts, remainderText)
			} else {
				remainderText := tc.convertIntegerToThaiDecimal(remainder)
				parts = append(parts, remainderText)
			}
		}

		return strings.Join(parts, "")
	}

	numInt := num.IntPart()
	if numInt < 0 || numInt > 9223372036854775807 {
		return tc.numberMap[0]
	}
	return tc.convertIntegerToThai(numInt)
}

func (tc *ThaiConverter) convertIntegerToThai(num int64) string {
	if num == 0 {
		return tc.numberMap[0]
	}

	var parts []string
	hasHigherUnits := false

	if num >= 100000 {
		hundredThousands := num / 100000
		parts = append(parts, tc.convertHundredsToThai(hundredThousands, false))
		parts = append(parts, "แสน")
		num = num % 100000
		hasHigherUnits = true
	}

	if num >= 10000 {
		tenThousands := num / 10000
		parts = append(parts, tc.convertHundredsToThai(tenThousands, false))
		parts = append(parts, "หมื่น")
		num = num % 10000
		hasHigherUnits = true
	}

	if num >= 1000 {
		thousands := num / 1000
		parts = append(parts, tc.convertHundredsToThai(thousands, false))
		parts = append(parts, "พัน")
		num = num % 1000
		hasHigherUnits = true
	}

	if num > 0 {
		parts = append(parts, tc.convertHundredsToThai(num, hasHigherUnits))
	}

	return strings.Join(parts, "")
}

func (tc *ThaiConverter) convertHundredsToThai(num int64, hasHigherUnits ...bool) string {
	if num == 0 {
		return ""
	}

	hasHigher := len(hasHigherUnits) > 0 && hasHigherUnits[0]
	var parts []string

	if num >= 100 {
		hundreds := num / 100
		if hundreds == 1 {
			parts = append(parts, "หนึ่งร้อย")
		} else {
			parts = append(parts, tc.numberMap[int(hundreds)]+"ร้อย")
		}
		num = num % 100
	}

	if num >= 10 {
		tens := num / 10
		if tens == 1 {
			parts = append(parts, "สิบ")
		} else if tens == 2 {
			parts = append(parts, "ยี่สิบ")
		} else {
			parts = append(parts, tc.numberMap[int(tens)]+"สิบ")
		}
		num = num % 10
	}

	if num > 0 {
		if num == 1 && (len(parts) > 0 || hasHigher) {
			parts = append(parts, "เอ็ด")
		} else {
			parts = append(parts, tc.numberMap[int(num)])
		}
	}

	return strings.Join(parts, "")
}

func ConvertToThaiBahtStatic(value decimal.Decimal) string {
	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(value)
}

func ConvertToThaiBahtFromString(value string) (string, error) {
	dec, err := decimal.NewFromString(value)
	if err != nil {
		return "", fmt.Errorf("invalid decimal string: %w", err)
	}
	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(dec), nil
}

func ConvertToThaiBahtFromInt(value int) string {
	dec := decimal.NewFromInt(int64(value))
	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(dec)
}

func ConvertToThaiBahtFromInt64(value int64) string {
	dec := decimal.NewFromInt(value)
	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(dec)
}

func ConvertToThaiBahtFromFloat64(value float64) string {
	str := strconv.FormatFloat(value, 'f', -1, 64)
	dec, err := decimal.NewFromString(str)
	if err != nil {
		dec = decimal.NewFromFloat(value)
	}
	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(dec)
}

func ConvertToThaiBahtFromAny(value interface{}) (string, error) {
	var dec decimal.Decimal
	var err error

	switch v := value.(type) {
	case string:
		dec, err = decimal.NewFromString(v)
		if err != nil {
			return "", fmt.Errorf("invalid decimal string: %w", err)
		}
	case int:
		dec = decimal.NewFromInt(int64(v))
	case int64:
		dec = decimal.NewFromInt(v)
	case int32:
		dec = decimal.NewFromInt(int64(v))
	case float64:
		str := strconv.FormatFloat(v, 'f', -1, 64)
		dec, err = decimal.NewFromString(str)
		if err != nil {
			dec = decimal.NewFromFloat(v)
		}
	case float32:
		str := strconv.FormatFloat(float64(v), 'f', -1, 32)
		dec, err = decimal.NewFromString(str)
		if err != nil {
			dec = decimal.NewFromFloat(float64(v))
		}
	case decimal.Decimal:
		dec = v
	default:
		return "", fmt.Errorf("unsupported type: %T, supported types: string, int, int64, float64, decimal.Decimal", value)
	}

	converter := NewThaiConverter()
	return converter.ConvertToThaiBaht(dec), nil
}
