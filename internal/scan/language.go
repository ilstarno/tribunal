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
	jsxSource
	javaSource
	kotlinSource
	rustSource
	cSource
	cppSource
	csharpSource
	apexSource
	abapSource
)

const (
	pythonSuffix      = ".py"
	javascriptSuffix  = ".js"
	javascriptModule  = ".mjs"
	javascriptCommon  = ".cjs"
	typescriptSuffix  = ".ts"
	typescriptModule  = ".mts"
	typescriptCommon  = ".cts"
	jsxSuffix         = ".jsx"
	javaSuffix        = ".java"
	kotlinSuffix      = ".kt"
	kotlinScript      = ".kts"
	rustSuffix        = ".rs"
	cSuffix           = ".c"
	commonHeader      = ".h"
	cppSuffix         = ".cpp"
	cppAlt            = ".cc"
	cppLegacy         = ".cxx"
	cppUpper          = ".C"
	cppHeader         = ".hpp"
	cppHeaderAlt      = ".hh"
	cppHeaderLegacy   = ".hxx"
	apexClassSuffix   = ".cls"
	apexTriggerSuffix = ".trigger"
	abapSuffix        = ".abap"
	csharpSuffix      = ".cs"
	typescriptReact   = ".tsx"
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
	case jsxSuffix:
		return jsxSource
	case javaSuffix:
		return javaSource
	case kotlinSuffix, kotlinScript:
		return kotlinSource
	case rustSuffix:
		return rustSource
	case cSuffix, commonHeader:
		return cSource
	case cppSuffix, cppAlt, cppLegacy, cppUpper, cppHeader, cppHeaderAlt, cppHeaderLegacy:
		return cppSource
	case csharpSuffix:
		return csharpSource
	case apexClassSuffix, apexTriggerSuffix:
		return apexSource
	case abapSuffix:
		return abapSource
	default:
		return unsupported
	}
}
