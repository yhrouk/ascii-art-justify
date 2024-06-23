package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

<<<<<<< HEAD
	jsf "jsf/functions"
)

var (
	errIndex = errors.New("usage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	errAlign = errors.New("usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
=======
	ascii "ascii/functions"
)

var (
	IndexError = errors.New("Usage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
	alignError = errors.New("Usage: go run . [OPTION] [STRING] [BANNER]\n\nExample: go run . --align=right something standard")
>>>>>>> justify-test
)

func main() {
	argsLen := len(os.Args)
	if argsLen < 2 || argsLen > 4 {
<<<<<<< HEAD
		fmt.Println(errAlign)
		return
=======
		fmt.Println(alignError)
		return 
>>>>>>> justify-test
	}

	var FileName string
	var alignType string
	var argIndex int

<<<<<<< HEAD
	if strings.HasPrefix(os.Args[1], "--output"){
		FileName = os.Args[1][9:]
		if FileName == "" || os.Args[1] == "--output" {
			fmt.Println(errIndex)
			return
		}
		argIndex = 2
	} else if strings.HasPrefix(os.Args[1],"--align="){
		alignType = os.Args[1][8:]
		if alignType == "" || os.Args[1] == "--align" {
			fmt.Println(errAlign)
=======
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
>>>>>>> justify-test
			return
		}
		argIndex = 2
	} else {
		argIndex = 1
<<<<<<< HEAD

	}

	if argsLen < argIndex+1 || argsLen > argIndex+2 {
		fmt.Println(errIndex)
=======
	}

	if argsLen < argIndex+1 || argsLen > argIndex+2 {
		fmt.Println(IndexError)
>>>>>>> justify-test
		return
	}

	inputString := os.Args[argIndex]

<<<<<<< HEAD
	validArg, hasInvalid := jsf.ValidateInput(inputString)
=======
	validArg, hasInvalid := ascii.ValidateInput(inputString)
>>>>>>> justify-test
	if hasInvalid {
		fmt.Printf("Error: invalid characters: [%s]\n", validArg)
		return
	}
	if validArg == "" {
		if FileName != "" && inputString == validArg {
<<<<<<< HEAD
			jsf.FileWriter("")
=======
			ascii.FileWriter("")
>>>>>>> justify-test
		}
		return
	}

	splited := strings.Split(validArg, "\\n")
	var bannerPath string

	if argsLen == argIndex+2 {
<<<<<<< HEAD
		bannerPath = jsf.GetBannerPath(os.Args[argIndex+1])
	} else {
		bannerPath = jsf.GetBannerPath("standard")
	}

	output := jsf.HandleNewLines(splited, bannerPath)

	if FileName != "" && !jsf.CheckFileName(FileName) {
=======
		bannerPath = ascii.GetBannerPath(os.Args[argIndex+1])
	} else {
		bannerPath = ascii.GetBannerPath("standard")
	}

	output := ascii.HandleNewLines(splited, bannerPath)

	if alignType != "" {
		output = ascii.AlignOutput(output, alignType)
	}

	if FileName != "" && !ascii.CheckFileName(FileName) {
>>>>>>> justify-test
		return
	}

	if FileName != "" {
<<<<<<< HEAD
		CompleteFileName := jsf.FileWriter(output)
		fmt.Printf("Output written in %s successfully!\n", CompleteFileName)
		return
=======
		CompleteFileName := ascii.FileWriter(output)
		fmt.Printf("Output written in %s successfully!\n", CompleteFileName)
>>>>>>> justify-test
	} else {
		fmt.Print(output)
	}
}
