package ascii

import (
	"log"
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

	s := strings.TrimSpace(string(out))

	width, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}

	return width
}
