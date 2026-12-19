// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

type coverageID string

const (
	abapTarget       coverageID = "abap"
	angularTarget    coverageID = "angular"
	apexTarget       coverageID = "apex"
	cTarget          coverageID = "c"
	cppTarget        coverageID = "cpp"
	csharpTarget     coverageID = "csharp"
	goTarget         coverageID = "go"
	javaTarget       coverageID = "java"
	javascriptTarget coverageID = "javascript"
	kotlinTarget     coverageID = "kotlin"
	nodeTarget       coverageID = "nodejs"
	pythonTarget     coverageID = "python"
	reactTarget      coverageID = "react"
	rubyTarget       coverageID = "ruby"
	rustTarget       coverageID = "rust"
	typescriptTarget coverageID = "typescript"
)

type coverageStatus string

const (
	builtInChecks    coverageStatus = "built_in_checks"
	sharedChecks     coverageStatus = "shared_source_checks"
	importOnlyChecks coverageStatus = "import_only"
)

type coverageTarget struct {
	ID     coverageID     `json:"id"`
	Status coverageStatus `json:"status"`
	Rules  []string       `json:"rule_ids"`
}
