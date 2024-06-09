package ascii

import (
	"os"
	"os/exec"
)

func GetTerminalCols() (string, error) {
	cmd := exec.Command("tput", "cols")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	return string(out), err
}
