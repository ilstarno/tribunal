// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

type question struct {
	ID                 questionID `json:"id"`
	Prompt             string     `json:"prompt"`
	Options            []string   `json:"options"`
	AllowNotApplicable bool       `json:"allow_not_applicable"`
}

func questions() []question {
	return []question{
		{ID: consequences, Prompt: "What could go wrong if this system makes the wrong decision?", Options: []string{"financial-loss", "access-change", "privacy-loss", "resource-contention", "service-disruption", "incorrect-record"}},
		{ID: actions, Prompt: "Which actions change consequential state?", Options: []string{"transfer", "grant-access", "publish-data", "allocate-resource", "change-state", "delete-record"}},
		{ID: authority, Prompt: "Which authority rules should this workflow follow?", Options: []string{"owner-only", "role-scoped", "tenant-scoped", "independent-approval", "delegated-authority", "controlled-override"}, AllowNotApplicable: true},
		{ID: lifecycle, Prompt: "Which conditions must hold before an action or remain true afterward?", Options: []string{"ordered-prerequisites", "valid-state", "expiry", "cancellation", "revocation", "terminal-state"}, AllowNotApplicable: true},
		{ID: entryPoints, Prompt: "Where can this workflow start or change state?", Options: []string{"ui", "api", "webhook", "queue", "scheduled-job", "database", "admin-console", "external-integration"}},
		{ID: evidence, Prompt: "What records can show what happened?", Options: []string{"ordered-event-trace", "audit-record", "transaction-record", "configuration-export", "test-result", "approved-policy"}},
		{ID: failureModes, Prompt: "Which outcomes must the system handle when work repeats or fails?", Options: []string{"retry", "concurrent-actions", "partial-failure", "rollback", "reconciliation", "deadline"}, AllowNotApplicable: true},
	}
}
