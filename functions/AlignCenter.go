package ascii

import "strings"

func AlignCenter(line string, terminalWidth int) string {
    lineWidth := len(line)
    if lineWidth >= terminalWidth {
        return line
    }
    paddingSize := (terminalWidth - lineWidth) / 2
    position := strings.Repeat(" ", paddingSize) + line
    return position
}
