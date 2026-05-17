package main

func CheckNumber(s string) bool {
	for _, number := range s {
		if number >= '0' && number <= '1' {
			return true
		}
	}
	return false
}
