package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	ascii "ascii/functions"
)

var (
	IndexError = errors.New("Usage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	alignError = errors.New("Usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
)

func main() {
	argsLen := len(os.Args)
	if argsLen < 2 || argsLen > 4 {
		fmt.Println(alignError)
		return 
	}

	var FileName string
	var alignType string
	var argIndex int

	if strings.HasPrefix(os.Args[1], "--output=") {
		FileName = os.Args[1][9:]
		if FileName == "" || os.Args[1] == "--output" {
			fmt.Println(IndexError)
			return 
		}
		argIndex = 2
	} else if strings.HasPrefix(os.Args[1], "--align=") {
		alignType = os.Args[1][8:]
		if alignType == "" || os.Args[1] == "--align" || !ascii.IsValidAlignType(alignType) {
			fmt.Println(alignError)
			return
		}
		argIndex = 2
	} else {
		argIndex = 1
	}

	if argsLen < argIndex+1 || argsLen > argIndex+2 {
		fmt.Println(IndexError)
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
