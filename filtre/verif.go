package filter

func SearchWord(s string, toFind string) bool {
	for i := 0; i <= len(s)-len(toFind); i++ {
		if toFind == s[i:i+len(toFind)] {
			return true
		}
	}
	return false
}

func HasString(ar []string, a string) bool {
	for _, v := range ar {
		if v == a {
			return true
		}
	}
	return false
}
