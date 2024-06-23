<<<<<<< HEAD
package jsf

import (
	"log"
=======

package ascii

import (
	"log"
	"os"
>>>>>>> justify-test
	"os/exec"
	"strconv"
	"strings"
)

func TerminalSize() int {
<<<<<<< HEAD
	cmd := exec.Command("tput", "cols")
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}

	s := strings.TrimSpace(string(out))

	width, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}

	return width
=======
	cmd := exec.Command("tput", "cols") 
	out, err := cmd.Output()

	if err != nil {
		log.Fatal(err) 
	}
	widthStr := strings.TrimSpace(string(out)) 
	width, err := strconv.Atoi(widthStr)       
	
	if err != nil {
		log.Fatal(err) 
	}
	return width 
>>>>>>> justify-test
}
