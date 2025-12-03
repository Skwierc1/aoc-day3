package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var inputFile string

func main() {
	// get the input file as an argument
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <input file>")
		os.Exit(1)
	}
	inputFile = os.Args[1]
	answer := 0

	lines := readAndParseInputFile()
	for _, line := range lines {
		integerValue, _ := strconv.Atoi(BruteForceFindLargestJoltage(line))
		answer += integerValue
	}

	fmt.Println(answer)
}

func readAndParseInputFile() []string {
	// read the input file
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		os.Exit(1)
	}

	// parse the input file
	lines := strings.Split(string(content), "\n")
	return lines
}

func BruteForceFindLargestJoltage(line string) string {
	// Find largest int in line
	largestNum := int(line[0] - '0')
	largestNumIndex := 0
	// Cant be last index
	for i := 0; i < len(line)-1; i++ {
		if int(line[i]-'0') > largestNum {
			largestNum = int(line[i] - '0')
			largestNumIndex = i
		}
	}

	// Find second largest int in line
	secondLargestNum := int(line[largestNumIndex+1] - '0')
	for i := largestNumIndex + 1; i < len(line); i++ {
		if int(line[i]-'0') > secondLargestNum {
			secondLargestNum = int(line[i] - '0')
		}
	}

	fmt.Println(largestNum, secondLargestNum)
	return strconv.Itoa(largestNum) + strconv.Itoa(secondLargestNum)
}
