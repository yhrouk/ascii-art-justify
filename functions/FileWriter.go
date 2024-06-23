<<<<<<< HEAD
package jsf
=======
package ascii
>>>>>>> justify-test

import (
	"fmt"
	"os"
	"strings"
)

func FileWriter(s string) string {
	fileName := os.Args[1][9:]

	if !strings.HasSuffix(fileName, ".txt") {
		fileName += ".txt"
	}

	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Println("Could not open", fileName)
		os.Exit(1)
	}

	_, err2 := file.WriteString(s)
	if err2 != nil {
		fmt.Println("Could not write text to", fileName)
	}

	defer file.Close()
	return fileName
}
