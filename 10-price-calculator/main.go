package main

import (
	"example.com/price-calculator/cmdmanager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}

	for _, taxRate := range taxRates {
		cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPricesJob(cmdm, taxRate)
		// fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		// priceJob := prices.NewTaxIncludedPricesJob(fm, taxRate)
		priceJob.Process()
	}
}
