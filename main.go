package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nEX: go run . --output=<fileName.txt> something standard")
		return
	}

	var outputFile string
	bannerType := "standard"
	var inputText string

	if len(os.Args) == 2 {
		inputText = os.Args[1]
	} else if len(os.Args) == 3 {
		if strings.HasPrefix(os.Args[1], "--output=") {
			outputFile = strings.TrimPrefix(os.Args[1], "--output=")
			inputText = os.Args[2]
		} else {
			inputText = os.Args[1]
			bannerType = os.Args[2]
		}
	} else {
		if strings.HasPrefix(os.Args[1], "--output=") {
			outputFile = strings.TrimPrefix(os.Args[1], "--output=")
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nEX: go run . --output=<fileName.txt> something standard")
			return
		}
		inputText = os.Args[2]
		bannerType = os.Args[3]
	}

	result := AsciiArt(inputText, bannerType)

	if outputFile == "" {
		fmt.Print(result)
	} else {
		err := os.WriteFile(outputFile, []byte(result), 0o644)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
	}
}

func AsciiArt(inputText string, bannerType string) string {
	bannerFile, err := os.ReadFile("banners/" + bannerType + ".txt")

	if err != nil {
		fmt.Print("Error: ", err)
		return ""
	}

	AsciiChar := strings.Split(string(bannerFile), "\n")
	words := strings.Split(inputText, "\\n")
	result := ""

	if strings.ReplaceAll(inputText, "\\n", "") == "" {
		return strings.Repeat("\n", len(words)-1)
	}

	for _, word := range words {
		if word == "" {
			result += "\n"
			continue
		}

		for i := 0; i < 8; i++ {
			for _, char := range word {
				result += AsciiChar[i+(int(char-' ')*9)+1]
			}
			result += "\n"
		}
	}

	return result
}
