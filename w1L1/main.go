package main

import "fmt"

func main() {
	// 1. Declare customer and plan details
	customerName := "Alex"
	planName := "Basic"
	basePrice := 20.00

	// 2. Declare usage details
	extraGB := 2.5
	ratePerGB := 5.00
	extraMinutes := 30 // int
	ratePerMin := 0.10 // float64

	// 3. Declare a constant tax rate (9%)
	const taxRate = 0.09

	// 4. Calculate costs (notice float64(extraMinutes) conversion!)
	dataOverage := extraGB * ratePerGB
	voiceOverage := float64(extraMinutes) * ratePerMin
	subtotal := basePrice + dataOverage + voiceOverage
	tax := subtotal * taxRate
	total := subtotal + tax

	// 5. Print a clean, formatted receipt
	fmt.Println("=== Telecom Usage Bill ===")
	fmt.Printf("Customer:      %s\n", customerName)
	fmt.Printf("Plan:          %s\n", planName)
	fmt.Printf("Base Price:    $%.2f\n", basePrice)
	fmt.Printf("Data Overage:  $%.2f\n", dataOverage)
	fmt.Printf("Voice Overage: $%.2f\n", voiceOverage)
	fmt.Printf("Subtotal:      $%.2f\n", subtotal)
	fmt.Printf("Tax (9%%):      $%.2f\n", tax)
	fmt.Printf("TOTAL DUE:     $%.2f\n", total)

	// 6. Inspect the type of total using %T
	fmt.Printf("\n(Debug) Type of total is: %T\n", total)
}
