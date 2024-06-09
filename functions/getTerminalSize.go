package ascii

import (
	"log"
	"os"
	"os/exec"
)

func GetTerminalCols() string {
	cmd := exec.Command("tput", "cols")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	log.Fatal(err)
	return string(out)
}
