package ascii

import "strings"

func AlignOutput(output, alignType string) string {
	terminalWidth := TerminalSize()
	lines := strings.Split(output, "\n")
	var alignedOutput strings.Builder

	for _, line := range lines {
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
		alignedOutput.WriteString("\n")
	}

	return alignedOutput.String()
}

