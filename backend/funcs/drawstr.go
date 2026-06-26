package asciiart

import (
	"strings"
)

func DrawStr(s string, o string, b string) string {
	arr := []string{}
	if b == "thinkertoy.txt" {
		arr = strings.Split(o, "\r\n\r\n")
	} else {
		arr = strings.Split(o, "\n\n")
	}

	s = strings.ReplaceAll(s, `\n`, "\n")

	lines := strings.Split(s, "\n")

	result := ""

	temp := 0
	for _, word := range lines {
		if word == "" {
			temp++
			if temp == len(lines) {
				break
			}
			result += "\n"
			continue
		}

		letters := []string{}
		for _, char := range word {
			if char < 32 || char > 126 {
				continue
			}
			letters = append(letters, arr[char-32])
		}

		for i := 0; i < 8; i++ {
			for _, letter := range letters {
				line := []string{}
				if b == "thinkertoy.txt" {
					line = strings.Split(letter, "\r\n")
				} else {
					line = strings.Split(letter, "\n")
				}
				result += line[i]
			}
			result += "\n"
		}
	}

	return result
}
