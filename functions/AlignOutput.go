package ascii

import "strings"

func AlignOutput(output, alignType string) string {
	terminalWidth := TerminalSize()
	lines := strings.Split(output, "\n")
	var alignedOutput strings.Builder

	for i, line := range lines {
		if line != "" {
			switch alignType {
			case "left":
				alignedOutput.WriteString(AlignLeft(line))
			case "right":
				alignedOutput.WriteString(AlignRight(line, terminalWidth))
			case "center":
				alignedOutput.WriteString(AlignCenter(line, terminalWidth))
			case "justify":
				alignedOutput.WriteString(AlignJustify(line, terminalWidth))
			}
		}
		if i < len(lines)-1 {
			alignedOutput.WriteString("\n")
		}
	}

	return alignedOutput.String()
}
