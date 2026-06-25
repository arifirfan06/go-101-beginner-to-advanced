package main

import "fmt"

type floatMap map[string]float64

func (m floatMap) output() {
	fmt.Println(m)
}

func main() {
	userName := make([]string, 2, 3)
	userName[0] = "Tia"

	userName = append(userName, "Big")
	userName = append(userName, "Top")

	fmt.Println(userName)

	courseRating := make(floatMap, 3) // 3 is for optimization, not a limit
	courseRating["go"] = 4.6
	courseRating["react"] = 4.9
	courseRating["angular"] = 4.1
	courseRating["php"] = 3.1

	courseRating.output()
	// fmt.Println(courseRating)
	// for index, value := range userName {
	// 	fmt.Println(index)
	// 	fmt.Println(value)
	// }
	for index, value := range courseRating {
		fmt.Println(index)
		fmt.Println(value)
	}
}

// type Product struct {
// 	id    string
// 	title string
// 	price float64
// }

// func main() {
// 	// website := []string{"https://google.com", "https://wololo.net"}
// 	website := map[string]string{
// 		"Google":             "https://google.com",
// 		"Amazon Web Service": "https://wololo.net",
// 	}
// 	fmt.Println(website)
// 	fmt.Println(website["Amazon Web Service"])
// 	website["Linkedin"] = "https://linkedin.com" // assign new value
// 	delete(website, "Google")
// 	fmt.Println(website)
// }

// EXERCISE
// func main() {
// 	hobArr := []string{"run", "attack", "defend"}
// 	fmt.Println(hobArr)
// }

// func main() {
// 	prices := []float64{10.11, 33.21} // empty / [] is slice
// 	fmt.Println(prices[1:])
// 	prices[1] = 97.90
// 	// prices[7] = 92.09 panic: runtime error: index out of range [7] with length 2
// 	// updatedPrices := append(prices, 5.77)
// 	prices = append(prices, 5.77)

// 	fmt.Println(prices)
// 	discountPrice := []float64{1.11, 26.3, 22.99}
// 	prices = append(prices, discountPrice...)
// }

// type Product struct {
// 	title string
// 	id    string
// 	price float64
// }

// func main() {
// 	var productNames [4]string = [4]string{"A good book"}
// 	prices := [4]float64{11.33, 33.11, 11.39, 43.55}
// 	fmt.Println(prices)
// 	fmt.Println(productNames)
// 	fmt.Println(prices[2])
// 	// featuredPrice := prices[1:3]
// 	featuredPrice := prices[1:]
// 	featuredPrice[0] = 199.00
// 	highlightedPrices := featuredPrice[:1]
// 	fmt.Println(highlightedPrices)
// 	fmt.Println(prices)
// 	fmt.Println(len(featuredPrice), cap(featuredPrice))
// 	highlightedPrices = highlightedPrices[:3]
// 	fmt.Println(highlightedPrices)
// 	fmt.Println(len(featuredPrice), cap(featuredPrice))
// }
