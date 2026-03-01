package utils

func CountThreshold(data []int, th int) int {
	cnt := 0
	for _, d := range data {
		if d >= th {
			cnt++
		}
	}
	return cnt
}

func CountThresholdRadio(data []int, th int) float64 {
	return float64(CountThreshold(data, th)) / float64(len(data))
}
