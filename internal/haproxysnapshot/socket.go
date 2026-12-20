// Project: Tribunal contributors
// Author: Indrit Zeqiri

package haproxysnapshot

import "strings"

const (
	statsKeyword     = "stats"
	socketKeyword    = "socket"
	minModeDigits    = 3
	maxModeDigits    = 4
	rootSlash        = '/'
	currentDirectory = "."
	parentDirectory  = ".."
)

type socketOption string

const (
	levelOption socketOption = "level"
	modeOption  socketOption = "mode"
	userOption  socketOption = "user"
	groupOption socketOption = "group"
)

func parseSocket(fields []string) (level, bool) {
	if len(fields) < socketHeadTokens || fields[0] != statsKeyword || fields[1] != socketKeyword ||
		!literalSocketPath(fields[2]) || (len(fields)-socketHeadTokens)%optionTokens != 0 {
		return levelNotStated, false
	}
	result := levelNotStated
	seen := make(map[socketOption]struct{}, optionCount)
	for i := socketHeadTokens; i < len(fields); i += optionTokens {
		key, value := socketOption(fields[i]), fields[i+1]
		if _, duplicate := seen[key]; duplicate {
			return levelNotStated, false
		}
		seen[key] = struct{}{}
		switch key {
		case levelOption:
			switch declared := level(value); declared {
			case levelUser, levelOperator, levelAdmin:
				result = declared
			default:
				return levelNotStated, false
			}
		case modeOption:
			if !validMode(value) {
				return levelNotStated, false
			}
		case userOption, groupOption:
			if !literalName(value) {
				return levelNotStated, false
			}
		default:
			return levelNotStated, false
		}
	}
	return result, true
}

func literalSocketPath(path string) bool {
	if len(path) < 2 || path[0] != rootSlash {
		return false
	}
	for part := range strings.SplitSeq(path[1:], "/") {
		switch part {
		case "", currentDirectory, parentDirectory:
			return false
		}
	}
	return true
}

func literalName(value string) bool {
	if !alpha(value[0]) && value[0] != '_' {
		return false
	}
	return !strings.ContainsRune(value, rootSlash)
}

func validMode(value string) bool {
	if len(value) < minModeDigits || len(value) > maxModeDigits {
		return false
	}
	for i := range len(value) {
		if value[i] < '0' || value[i] > '7' {
			return false
		}
	}
	return true
}
