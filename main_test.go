package main

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestOutput(t *testing.T) {
	tests := []struct {
		input  string
		banner string
	}{
		{input: "hello", banner: "standard"},
		{input: "hello world", banner: "shadow"},
		{input: "nice 2 meet you", banner: "thinkertoy"},
		{input: "you & me", banner: "standard"},
		{input: "123", banner: "shadow"},
		{input: "ABCDEFGHIJKLMNOPQRSTUVWXYZ", banner: "shadow"},
		{input: "It's Working", banner: "thinkertoy"},
		{input: "FirstTest", banner: "shadow"},
		{input: "123 -> #$%", banner: "standard"},
		{input: "432 -> #$%&@", banner: "shadow"},
		{input: "There", banner: "shadow"},
		{input: "2 you", banner: "thinkertoy"},
		{input: "Abduh Dudud", banner: "shadow"},
		{input: "Testing long output!", banner: "standard"},
		{input: "First\\nTest", banner: "shadow"},
		{input: "special #!", banner: "thinkertoy"},
		{input: "([]){}<>", banner: "shadow"},
		{input: "Tilde ~ and caret ^", banner: "thinkertoy"},
		{input: "", banner: "thinkertoy"},
		{input: "\\n\\n\\n", banner: "shadow"},
		{input: "\\n\\n\\nHello\\n\\n\\nWorld\\n\\n\\n", banner: "standard"},
		{input: "123\\n\\n\\n456", banner: "shadow"},
	}

	for _, test := range tests {
		cmd := exec.Command("go", "run", ".", test.input, test.banner)
		var out strings.Builder
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			t.Fatalf("Error: %v", err)
		}

		output := out.String()

		// Read the expected output from the file
		expectedOutputStr, err := readExpectedOutput("test-cases.txt", test.input, test.banner)
		if err != nil {
			t.Fatalf("Error: failed to read expected output: %v", err)
		}

		// Compare the actual output with the expected output
		if strings.TrimSpace(output) != strings.TrimSpace(expectedOutputStr) {
			t.Errorf("Error: test fails when given the test case:\n\t\"%s\" \"%s\",\ngot:\n%s\nexpected:\n%s",
				test.input, test.banner, expectedOutputStr, output)
		}
	}
}

// Helper function to read the expected output from the file using bufio
func readExpectedOutput(fileName, input, banner string) (string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var expectedOutputLines []string
	scanner := bufio.NewScanner(file)
	recording := false

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "#"+input+"#"+banner) {
			recording = true
			continue
		}

		if recording {
			if strings.HasPrefix(line, "#") {
				break
			}
			expectedOutputLines = append(expectedOutputLines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(expectedOutputLines, "\n"), nil
}
