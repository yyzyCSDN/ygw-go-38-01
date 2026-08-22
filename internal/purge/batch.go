package purge

// Batch is a planned purge operation.
type Batch struct {
	Keys  []string
	Size  int
	Limit int
}

// Plan splits a key list into batches of at most limit keys.
func Plan(keys []string, limit int) []Batch {
	if limit <= 0 {
		limit = 100
	}
	batches := make([]Batch, 0)
	for start := 0; start < len(keys); start += limit {
		end := start + limit
		if end > len(keys) {
			end = len(keys)
		}
		part := keys[start:end]
		batches = append(batches, Batch{Keys: part, Size: len(part), Limit: limit})
	}
	return batches
}

// Total returns the total number of keys across batches.
func Total(batches []Batch) int {
	total := 0
	for _, b := range batches {
		total += b.Size
	}
	return total
}
