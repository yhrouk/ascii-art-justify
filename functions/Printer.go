<<<<<<< HEAD
package jsf
=======
package ascii
>>>>>>> justify-test

import (
	"strings"
)

func Printer(ascLine [][]string) string {
	if len(ascLine) == 0 {
		return ""
	}
	var result strings.Builder
	for line := 0; line < len(ascLine[0]); line++ {
		for char := 0; char < len(ascLine); char++ {
			result.WriteString(ascLine[char][line])
		}
		result.WriteString("\n")
	}
	return result.String()
}
