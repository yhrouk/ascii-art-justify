
package ascii

import (
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func TerminalSize() int {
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
}
