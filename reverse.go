package main

func encrypt_reverse(s string) string {
	var result string 

	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = ('z' - rune(r)) + 'a'
		
		} else if r >= 'A' && r <= 'Z' {
			r = ('Z' - rune(r)) + 'A'
		}
		
		result += string(r)
	}
		return result	
}

func decrypt_reverse(s string) string {
	var result string 

	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = ('z' - rune(r)) + 'a'
		
		} else if r >= 'A' && r <= 'Z' {
			r = ('Z' - rune(r)) + 'A'
		}
		
		result += string(r)
	}
		return result	
}

