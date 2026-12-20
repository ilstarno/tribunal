// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

type sonarReport struct {
	Rules  []sonarRule  `json:"rules"`
	Issues []sonarIssue `json:"issues"`
}

type sonarRule struct {
	ID                 string        `json:"id"`
	Name               string        `json:"name"`
	Description        string        `json:"description"`
	Engine             string        `json:"engineId"`
	CleanCodeAttribute string        `json:"cleanCodeAttribute"`
	Type               string        `json:"type"`
	Severity           string        `json:"severity"`
	Impacts            []sonarImpact `json:"impacts"`
}

type sonarImpact struct {
	SoftwareQuality string `json:"softwareQuality"`
	Severity        string `json:"severity"`
}

type sonarIssue struct {
	Rule            string        `json:"ruleId"`
	PrimaryLocation sonarLocation `json:"primaryLocation"`
}

type sonarLocation struct {
	Message   string         `json:"message"`
	FilePath  string         `json:"filePath"`
	TextRange sonarTextRange `json:"textRange"`
}

type sonarTextRange struct {
	StartLine uint32 `json:"startLine"`
}
