package ascii

import (
    "strings"
)

func AlignJustify(line string, terminalWidth int) string {
    // If the line length is greater than or equal to the width or contains no spaces, return the line as is
    if len(line) >= terminalWidth || !strings.Contains(line, " ") {
        return line
    }

    // Split the line into words
    words := strings.Split(line, " ")
    if len(words) == 1 {
        return line
    }

    // Calculate the total spaces needed
    spaces := terminalWidth - len(strings.Join(words, ""))
    spacesBetweenWords := spaces / (len(words) - 1)
    extraSpaces := spaces % (len(words) - 1)

    var justifiedLine strings.Builder
    for i, word := range words {
        justifiedLine.WriteString(word)
        if i < len(words)-1 {
            justifiedLine.WriteString(strings.Repeat(" ", spacesBetweenWords))
            if extraSpaces > 0 {
                justifiedLine.WriteString(" ")
                extraSpaces--
            }
        }
    }

    return justifiedLine.String()
}
