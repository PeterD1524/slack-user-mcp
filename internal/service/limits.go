package service

func clampLimit(value, fallback, max int) int {
	switch {
	case value <= 0:
		return fallback
	case value > max:
		return max
	default:
		return value
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
