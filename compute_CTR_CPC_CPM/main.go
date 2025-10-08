package main

import "fmt"

func adMetrics(impression, clicks int, spend float64) (ctr, cpc, cpm float64) {
	if impression > 0 {
		ctr = float64(clicks) / float64(impression)
		cpm = (spend / float64(impression)) * 1000
	}
	if clicks > 0 {
		cpc = spend / float64(clicks)
	}
	return
}

func main() {
	impression := 10000
	clicks := 123
	spend := 56.5
	ctr, cpc, cpm := adMetrics(impression, clicks, spend)
	fmt.Printf("CTR=%.4f CPC=%.2f CPM=%.2f\n", ctr, cpc, cpm)
}
