package main

import (
	"fmt"

	"thai-baht-converter/converter"

	"github.com/shopspring/decimal"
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
