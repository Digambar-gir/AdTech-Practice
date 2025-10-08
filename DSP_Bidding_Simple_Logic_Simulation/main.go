// Simulate a simple DSP that receives multiple impressions and decides whether to bid or skip based on targeting (e.g., country).

package main

import "fmt"

type impression struct {
	ID      string
	Country string
}

func decideBid(imp impression, decidedCountry string) (isDecided bool, bidPrice float64) {
	if imp.Country == decidedCountry {
		return true, 10.0
	}
	return false, 0
}

func main() {
	imps := []impression{
		{"1", "US"},
		{"1", "IN"},
		{"1", "JP"},
	}

	for _, imp := range imps {
		isDecided, bidPrice := decideBid(imp, "IN")
		if isDecided {
			fmt.Printf("Bidding on %s for $%.2f CPM \n", imp.ID, bidPrice)
		} else {
			fmt.Printf("Skipping %s (not target) \n", imp.ID)
		}
	}
}
