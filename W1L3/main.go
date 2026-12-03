package main

import (
	"errors"
	"fmt"
)

// 1. Sentinel errors (always start with "Err")
var (
	ErrUnknownPlan   = errors.New("unknown plan")
	ErrNegativeUsage = errors.New("usage cannot be negative")
)

// 2. Function returning MULTIPLE values: (basePrice, includedGB, error)
func getPlanDetails(planCode string) (float64, float64, error) {
	switch planCode {
	case "basic":
		return 20.00, 10.0, nil
	case "plus":
		return 35.00, 25.0, nil
	case "unlimited":
		return 50.00, 100.0, nil
	default:
		// Wrap ErrUnknownPlan with extra context using %w
		return 0, 0, fmt.Errorf("lookup plan %q: %w", planCode, ErrUnknownPlan)
	}
}

// 3. Function calculating overage with input validation
func calculateDataOverage(usedGB, includedGB, ratePerGB float64) (float64, error) {
	if usedGB < 0 {
		return 0, fmt.Errorf("data usage %.1f GB: %w", usedGB, ErrNegativeUsage)
	}
	if usedGB <= includedGB {
		return 0, nil // within limit, no charge, no error
	}
	extraGB := usedGB - includedGB
	return extraGB * ratePerGB, nil
}

// 4. Function combining everything to calculate the final bill
func calculateBill(planCode string, usedGB, taxRate float64) (float64, error) {
	basePrice, includedGB, err := getPlanDetails(planCode)
	if err != nil {
		// Pass the error up the chain with even more context!
		return 0, fmt.Errorf("calculate bill: %w", err)
	}

	overage, err := calculateDataOverage(usedGB, includedGB, 5.00)
	if err != nil {
		return 0, fmt.Errorf("calculate bill: %w", err)
	}

	subtotal := basePrice + overage
	tax := subtotal * taxRate
	total := subtotal + tax
	return total, nil
}

// Helper function to print a bill or show a friendly error message
func printBillCheck(planCode string, usedGB float64) {
	fmt.Printf("\n--- Checking plan=%q, usedGB=%.1f ---\n", planCode, usedGB)

	total, err := calculateBill(planCode, usedGB, 0.10)
	if err != nil {
		fmt.Println("Raw error:", err)

		// Inspect the wrapped error cleanly using errors.Is
		if errors.Is(err, ErrUnknownPlan) {
			fmt.Println("Tip: Valid plans are basic, plus, or unlimited.")
		} else if errors.Is(err, ErrNegativeUsage) {
			fmt.Println("Tip: Data usage must be 0 or greater.")
		}
		return
	}

	fmt.Printf("Success! Final Total (incl. 10%% tax): $%.2f\n", total)
}

func main() {
	// Case 1: Valid bill (Basic $20 + 2 GB extra * $5 = $30 + 10% tax = $33.00)
	printBillCheck("basic", 12.0)

	// Case 2: Invalid plan name
	printBillCheck("gold", 5.0)

	// Case 3: Negative data usage
	printBillCheck("plus", -3.0)
}
