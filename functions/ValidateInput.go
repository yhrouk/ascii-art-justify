<<<<<<< HEAD
package jsf
=======
package ascii
>>>>>>> justify-test

func ValidateInput(arg string) (string, bool) {
	var invalid string
	for _, char := range arg {
		if char < 32 || char > 126 {
			invalid += string(char)
		}
	}
	if invalid != "" {
		return invalid, true
	}
	return arg, false
}
