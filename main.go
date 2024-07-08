package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	ascii "ascii/functions"
)

var (
	errIndex = errors.New("usage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	errAlign = errors.New("usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
)

func main() {
	argsLen := len(os.Args)
	if argsLen < 2 || argsLen > 5 {
		fmt.Println(errAlign)
		return
	}
	
	var FileName string
	var alignType string
	argIndex := 1
	
	for i := 1; i < argsLen; i++ {
        arg := os.Args[i]
        if arg == "--output" {
            fmt.Println(errIndex)
            return
        } else if arg == "--align" {
            fmt.Println(errAlign)
            return
        } else if strings.HasPrefix(arg, "--output=") {
            FileName = arg[9:]
            if FileName == "" {
                fmt.Println(errIndex)
                return
            }
            argIndex++
        } else if strings.HasPrefix(arg, "--align=") {
            alignType = arg[8:]
            if alignType == "" || !ascii.IsValidAlignType(alignType) {
                fmt.Println(errAlign)
                return
            }
            argIndex++
        } else {
            break
        }
    }
	if argIndex >= argsLen {
		if FileName != "" {
			fmt.Println(errIndex)
		} else if alignType != "" {
			fmt.Println(errAlign)
		}
		return
	}

	if argsLen < argIndex+1 || argsLen > argIndex+2 {
		fmt.Println(errAlign)
		return
	}

	inputString := os.Args[argIndex]

	validArg, hasInvalid := ascii.ValidateInput(inputString)
	if hasInvalid {
		fmt.Printf("Error: invalid characters: [%s]\n", validArg)
		return
	}
	if validArg == "" {
		if FileName != "" && inputString == validArg {
			ascii.FileWriter("")
		}
		return
	}

	splited := strings.Split(validArg, "\\n")
	var bannerPath string

	if argsLen == argIndex+2 {
		bannerPath = ascii.GetBannerPath(os.Args[argIndex+1])
	} else {
		bannerPath = ascii.GetBannerPath("standard")
	}

	output := ascii.HandleNewLines(splited, bannerPath)

	if alignType != "" {
		output = ascii.AlignOutput(output, alignType)
	}

	if FileName != "" && !ascii.CheckFileName(FileName) {
		return
	}

	if FileName != "" {
		CompleteFileName := ascii.FileWriter(output)
		fmt.Printf("Output written in %s successfully!\n", CompleteFileName)
	} else {
		fmt.Print(output)
	}
}
