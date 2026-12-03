package main

import (
	"errors"
	"fmt"
)

var ErrUnknownPlan = errors.New("unknown plan")

// lookupPlanPrice uses a map + the comma-ok idiom to return a price safely.
func lookupPlanPrice(catalog map[string]float64, planCode string) (float64, error) {
	price, ok := catalog[planCode]
	if !ok {
		return 0, fmt.Errorf("plan %q: %w", planCode, ErrUnknownPlan)
	}
	return price, nil
}

// summarizeUsage loops over a slice of daily GB usage and returns total GB and peak day GB.
func summarizeUsage(dailyGB []float64) (float64, float64) {
	total := 0.0
	peak := 0.0

	for _, gb := range dailyGB {
		total += gb
		if gb > peak {
			peak = gb
		}
	}
	return total, peak
}

func main() {
	// --- PART 1: SLICES ---
	// Start with 5 days of customer data usage (in GB)
	dailyGB := []float64{1.2, 2.5, 0.8, 3.0, 1.5}

	// Add Day 6 and Day 7 using append (remember to assign back!)
	dailyGB = append(dailyGB, 2.0, 1.5)

	fmt.Println("=== Weekly Data Usage (Slice) ===")
	for i, gb := range dailyGB {
		fmt.Printf("Day %d: %.1f GB\n", i+1, gb)
	}

	totalGB, peakGB := summarizeUsage(dailyGB)
	fmt.Printf("Days recorded: %d | Total: %.2f GB | Peak single day: %.2f GB\n",
		len(dailyGB), totalGB, peakGB)

	// Sub-slice example: weekend usage (Days 6 and 7 -> indices 5 and 6)
	weekendGB := dailyGB[5:]
	fmt.Println("Weekend usage (Days 6-7):", weekendGB)

	// --- PART 2: MAPS ---
	// Initialize a plan catalog map
	planCatalog := map[string]float64{
		"basic":     20.00,
		"plus":      35.00,
		"unlimited": 50.00,
	}

	// Add a temporary promo plan, then remove it with delete()
	planCatalog["promo"] = 15.00
	delete(planCatalog, "promo")

	fmt.Println("\n=== Available Plans (Map - notice random order!) ===")
	for code, price := range planCatalog {
		fmt.Printf("- %-10s $%.2f/month\n", code, price)
	}

	// Test looking up a valid plan AND a missing plan
	fmt.Println("\n=== Plan Lookups (Comma-Ok Idiom) ===")
	plansToCheck := []string{"plus", "gold"}
	for _, code := range plansToCheck {
		price, err := lookupPlanPrice(planCatalog, code)
		if err != nil {
			fmt.Println("Lookup failed:", err)
			continue
		}
		fmt.Printf("Plan %q costs $%.2f/month\n", code, price)
	}
}
