package main

import "fmt"

func main() {
	// 1. Pick plan details using switch
	planCode := "plus"
	var basePrice float64
	var includedGB float64

	switch planCode {
	case "basic":
		basePrice = 20.00
		includedGB = 10.0
	case "plus":
		basePrice = 35.00
		includedGB = 25.0
	case "unlimited":
		basePrice = 50.00
		includedGB = 100.0
	default:
		fmt.Println("Error: unknown plan:", planCode)
		return // exits func main() immediately so the rest does not run
	}

	// 2. Check data usage using if / else if / else
	usedGB := 28.5
	var overageCost float64

	if usedGB < 0 {
		fmt.Println("Error: data usage cannot be negative")
		return
	} else if usedGB <= includedGB {
		fmt.Println("Usage is within your plan limit! No extra charge.")
		overageCost = 0
	} else {
		extraGB := usedGB - includedGB
		overageCost = extraGB * 5.00
		fmt.Printf("Over limit by %.1f GB -> Overage charge: $%.2f\n", extraGB, overageCost)
	}

	// 3. Print a 3-month forecast using a for loop
	fmt.Println("\n=== 3-Month Billing Forecast ===")
	monthlyTotal := basePrice + overageCost
	runningTotal := 0.0

	for month := 1; month <= 3; month++ {
		runningTotal += monthlyTotal
		fmt.Printf("Month %d: $%.2f (Cumulative: $%.2f)\n", month, monthlyTotal, runningTotal)
	}
}
