package main

func CheckNumber(s string) bool {
	for _, word := range s {
		if (word >= '0' && word <= '1') {
			return true
		}
	}
	return false
}
