package ingest

type sarifResult struct {
	Rule      string          `json:"ruleId"`
	Locations []sarifLocation `json:"locations"`
}
