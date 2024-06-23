<<<<<<< HEAD
package jsf
=======
package ascii
>>>>>>> justify-test

import (
	"fmt"
	"strings"
)

func CheckFileName(FileName string) bool {
	if strings.HasPrefix(FileName, "./banners/") || strings.HasPrefix(FileName, "banners/") {
		if !NotBanner(FileName[10:]) || !NotBanner(FileName[8:]) {
			fmt.Printf("Error: \"%s\" file is not editable inside banners directory!\n", FileName)
			return false
		}

		fmt.Println("Error: you can't create a file inside the banners directory!")
		return false
	}
	return true
}
