// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type coverageReport struct {
	Version                  int              `json:"version"`
	TraceCheckFamilies       int              `json:"trace_check_families"`
	NotImplementedFamilies   int              `json:"not_implemented_families"`
	NativeEvidenceExtraction bool             `json:"native_evidence_extraction"`
	Families                 []familyCoverage `json:"families"`
}

func summarizeCoverage(families []familyCoverage) coverageReport {
	report := coverageReport{Version: schemaVersion, Families: families}
	for _, family := range families {
		switch family.Status {
		case traceCheck:
			report.TraceCheckFamilies++
		case notImplemented:
			report.NotImplementedFamilies++
		}
	}
	return report
}
