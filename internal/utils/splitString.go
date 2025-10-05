package utils

import "bytes"

func SplitString(s string, delimitator rune) []string {
	parts := []string{}
	curentPart := bytes.Buffer{}

	for _, ch := range s {
		if ch == delimitator {
			parts = append(parts, curentPart.String())
			curentPart.Reset()
		} else {
			curentPart.WriteRune(ch)
		}
	}

	if curentPart.Len() > 0 || len(parts) == 0 {
		parts = append(parts, curentPart.String())
	}

	return parts
}
