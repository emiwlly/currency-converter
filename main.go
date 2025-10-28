package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ExchangeResponse struct {
	BaseCode string             `json:"base_code"`
	Rates    map[string]float64 `json:"rates"`
}

func main() {
	base := "USD"
	target := "BRL"
	var amount float64

	fmt.Printf("Enter amount in %s: ", base)
	fmt.Scanln(&amount)

	url := fmt.Sprintf("https://open.er-api.com/v6/latest/%s", base)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error requesting API:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("API response error: %d\n", resp.StatusCode)
		return
	}

	var data ExchangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	if len(data.Rates) == 0 {
		fmt.Println("No currencies found! Check the API or endpoint.")
		return
	}

	rate, ok := data.Rates[target]
	if !ok {
		fmt.Printf("Currency %s not found!\n", target)
		fmt.Printf("Available currencies: %d\n", len(data.Rates))
		return
	}

	converted := amount * rate
	fmt.Printf("💱 %.2f %s = %.2f %s (rate: %.4f)\n", amount, base, converted, target, rate)
}
