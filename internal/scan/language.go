// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "path"

type language uint8

const (
	unsupported language = iota
	goSource
	pythonSource
	javascriptSource
	typescriptSource
	tsxSource
)

const (
	pythonSuffix     = ".py"
	javascriptSuffix = ".js"
	javascriptModule = ".mjs"
	javascriptCommon = ".cjs"
	typescriptSuffix = ".ts"
	typescriptModule = ".mts"
	typescriptCommon = ".cts"
	typescriptReact  = ".tsx"
)

func sourceLanguage(name string) language {
	switch path.Ext(name) {
	case goSuffix:
		return goSource
	case pythonSuffix:
		return pythonSource
	case javascriptSuffix, javascriptModule, javascriptCommon:
		return javascriptSource
	case typescriptSuffix, typescriptModule, typescriptCommon:
		return typescriptSource
	case typescriptReact:
		return tsxSource
	default:
		return unsupported
	}
}
