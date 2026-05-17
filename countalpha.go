package main

func CountAlpha(s string) int {
	count := 0
	for _, word := range s {
		if (word >= 'A' && word <= 'Z' || word >= 'a' && word <= 'z') {
			count++
		}
	}
	return count
}