package ascii

import "strings"

func AlignRight(line string, terminalWidth int) string {
    
    lineWidth := len(line)
    if lineWidth >= terminalWidth {
        return line
    }
    paddingSize := terminalWidth - lineWidth
    position := strings.Repeat(" ", paddingSize) + line
    return position
}
