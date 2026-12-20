// Project: Tribunal contributors
// Author: Indrit Zeqiri

package haproxysnapshot

import "strings"

const (
	headerTokens     = 1
	maxTokenBytes    = 512
	socketHeadTokens = 3
	optionTokens     = 2
	optionCount      = 4
	maxLineTokens    = socketHeadTokens + optionCount*optionTokens
)

func splitLine(line string) ([]string, bool) {
	if body, hasLF := strings.CutSuffix(line, "\n"); hasLF {
		line = strings.TrimSuffix(body, "\r")
	}
	if strings.ContainsRune(line, '\r') {
		return nil, false
	}
	var fields []string
	for len(line) > 0 {
		line = strings.TrimLeft(line, " \t")
		if len(line) == 0 || line[0] == '#' {
			break
		}
		end := strings.IndexAny(line, " \t")
		if end < 0 {
			end = len(line)
		}
		word := line[:end]
		if len(fields) >= maxLineTokens || len(word) > maxTokenBytes || !validToken(word) {
			return nil, false
		}
		if fields == nil {
			fields = make([]string, 0, maxLineTokens)
		}
		fields = append(fields, word)
		line = line[end:]
	}
	return fields, true
}

func validToken(word string) bool {
	for i := range len(word) {
		c := word[i]
		if !alphanumeric(c) && c != '/' && c != '.' && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

func alpha(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func alphanumeric(c byte) bool {
	return alpha(c) || (c >= '0' && c <= '9')
}
