package main



func encrypt_rot13(s string) string {
	
	var result string
	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + 13)%26
		
		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + 13)%26
		}
		
		result += string(r)
	}
		return result		
}

func decrypt_rot13(s string) string {
	
	var result string
	for _, r:= range s {
		
		if r >= 'a' && r <= 'z' {
			r = 'a' + (r - 'a' + 13)%26
		
		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r - 'A' + 13)%26
		}
		
		result += string(r)
	}
		return result		
}

