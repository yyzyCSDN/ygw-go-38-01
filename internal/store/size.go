package store

// SizeOf estimates the byte usage of one entry's key and body.
func SizeOf(key string, body []byte) int {
	return len(key) + len(body) + 128
}

// Fits reports whether adding size would stay within the budget.
func Fits(used int64, size int, budget int64) bool {
	return used+int64(size) <= budget
}

// OverBudget reports whether the current usage exceeds the budget.
func OverBudget(used int64, budget int64) bool {
	return used > budget
}
