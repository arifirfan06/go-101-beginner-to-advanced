package main

import (
	"fmt"

	"example.com/price-calculator/filemanager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRate := []float64{0, 0.3, 1.1, 0.5}
	doneChannels := make([]chan bool, len(taxRate))
	errorChans := make([]chan error, len(taxRate))
	for index, taxRate := range taxRate {
		doneChannels[index] = make(chan bool)
		errorChans[index] = make(chan error)
		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		// cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPriceJob(fm, taxRate)
		go priceJob.Process(doneChannels[index], errorChans[index])
		// if err != nil {
		// 	fmt.Println("Error occured")
		// 	fmt.Println(err)
		// }
	}

	for index := range taxRate {
		select {
		case err := <-errorChans[index]:
			if err != nil {
				fmt.Println(err)
			}
		case <-doneChannels[index]:
			fmt.Println("Done")
		}
	}
}
