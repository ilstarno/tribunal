// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

type stream string

const (
	reviewPackagesXML     stream = "tribunal-review-packages-xml"
	caseEvidenceXML       stream = "tribunal-case-evidence-xml"
	noInput               stream = "none"
	noOutput              stream = noInput
	selectionJSON         stream = "tribunal-file-selection-json"
	scopedDocketJSON      stream = "tribunal-scoped-scan-json"
	osvJSON               stream = "osv-record-array-json"
	advisoryJSON          stream = "tribunal-dependency-advisory-json"
	goSource              stream = "go-source"
	docketJSON            stream = "tribunal-docket-json"
	ciAssertionReport     stream = "junit-xml-or-tap-14"
	reportJSON            stream = "tribunal-report-json"
	reviewStatusJSON      stream = "tribunal-review-status-json"
	reviewStatusNoteJSON  stream = "tribunal-review-status-note-json"
	caseJSON              stream = "tribunal-case-report-json"
	disclosureJSON        stream = "tribunal-disclosure-draft-json"
	cveRecordJSON         stream = "cve-record-format-5.2-json"
	cveSnapshotJSON       stream = "tribunal-cve-record-snapshot-json"
	inTotoStatementJSON   stream = "in-toto-statement-v1-json"
	inTotoLintJSON        stream = "tribunal-in-toto-statement-lint-json"
	openVEXDocumentJSON   stream = "openvex-0.2.0-json"
	openVEXSnapshotJSON   stream = "tribunal-openvex-status-snapshot-json"
	staticHTML            stream = "static-html"
	journalNDJSON         stream = "tribunal-journal-ndjson"
	contractJSON          stream = "tribunal-contract-json"
	ruleCatalogJSON       stream = "tribunal-rule-catalog-json"
	coverageCatalogJSON   stream = "tribunal-coverage-catalog-json"
	buildVersionJSON      stream = "tribunal-build-info-json"
	sarifJSON             stream = "sarif-2.1.0-json"
	sonarIssueJSON        stream = "sonarqube-generic-issues-json"
	policyModelJSON       stream = "tribunal-authorization-model-json"
	policyCertificateJSON stream = "tribunal-authorization-certificate-json"
	diagnosticJSON        stream = "tribunal-diagnostic-json"
	markdown              stream = "markdown"
	filename              stream = "filename"
	proposalLine          stream = "tribunal-review-proposal-ndjson"
	consultLines          stream = "tribunal-consultation-ndjson"
	sqlConsultInput       stream = "tribunal-sql-consultation-input-ndjson"
	sqlConsultOutput      stream = "tribunal-sql-consultation-output-ndjson"
)

const (
	ssvcCISACoordinatorInputJSON    stream = "tribunal-ssvc-cisa-coordinator-input-json"
	ssvcCISACoordinatorDecisionJSON stream = "tribunal-ssvc-cisa-coordinator-decision-json"
)

const (
	csafVEXDocumentJSON stream = "csaf-vex-2.0-json"
	csafVEXSnapshotJSON stream = "tribunal-csaf-vex-status-snapshot-json"
)

const slsaProvenanceLintJSON stream = "tribunal-slsa-provenance-lint-json"

const (
	cycloneDXVEXDocumentJSON stream = "cyclonedx-1.6-json"
	cycloneDXVEXSnapshotJSON stream = "tribunal-cyclonedx-vex-status-snapshot-json"
)

const gitLabCodeQualityJSON stream = "gitlab-code-quality-json"

const (
	nginxLocationConf          stream = "nginx-location-conf"
	nginxAutoindexSnapshotJSON stream = "tribunal-nginx-autoindex-snapshot-json"
)

const (
	reviewJournalPairNDJSON stream = "tribunal-journal-pair-ndjson"
	reviewDeltaJSON         stream = "tribunal-review-delta-json"
)

const (
	haProxyGlobalCfg                stream = "haproxy-global-cfg"
	haProxyStatsSocketsSnapshotJSON stream = "tribunal-haproxy-stats-sockets-snapshot-json"
)
