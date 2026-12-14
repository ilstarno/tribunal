package cli

type stream string

const (
	noInput       stream = "none"
	goSource      stream = "go-source"
	docketJSON    stream = "tribunal-docket-json"
	reportJSON    stream = "tribunal-report-json"
	journalNDJSON stream = "tribunal-journal-ndjson"
	contractJSON  stream = "tribunal-contract-json"
)
