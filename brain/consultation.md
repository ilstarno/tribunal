# Consultation protocol

A developer or coding tool selects one finding. Start `tribunal consult RULE PATH LINE` with stdin and stdout connected as pipes. Read the first newline-delimited JSON object before attempting to write a response.

The request contains `version: 1`, `kind: "review-request"`, a fresh `case` identifier, the finding's `rule`, `path`, and `line`, and review instructions. It does not include source or a journal. The caller owns the choice of model, its permissions, and whether any information is shared.

Send one newline-terminated object. In this example, substitute the exact case identifier from the request:

~~~json
{"version":1,"kind":"review-proposal","case":"<case>","assessment":"likely-issue","explanation":"The setting is explicitly disabled.","proposed_change":"Restore certificate verification.","regression_check":"Rerun the check and test intended certificate trust."}
~~~

Assessment is `likely-issue`, `needs-context`, or `not-an-issue`. Explanation is always required. A likely issue also requires a proposed change and a regression check. Fields are plain text and bounded to 2,048 bytes each. The line limit is 16 KiB. Unknown members and conflicting case identifiers are rejected.

Tribunal answers with `kind: "review-record"` and `status: "needs-human-review"`. A proposed change is not a verified fix. A developer reviews and applies any change separately, then reruns the relevant checks. No commands, patches, uploads, or network calls are executed by this protocol. Caller-side timeouts should cancel an unanswered process.

## Proposal shape

`tribunal consult-schema` prints a JSON Schema Draft 2020-12 document without reading input. It describes the proposal object only, not a request or final record. A likely issue requires nonempty change and regression fields; other assessments may omit them. Present optional fields are strings in the schema; the current Go decoder may also treat null as empty for an optional field.

Schema conformance does not authorize anything. Go still matches the case to the live request and checks the newline frame, byte bounds, nonblank text and disallowed Unicode characters. Duplicate-key rejection belongs to the JSON parser. This schema is not a provider-specific API or a claim of provider compatibility.


## Bring your own agent (BYOA)

For a privacy-minimal handoff, use the same local commands with any existing signed-in coding client or other assistant. No Tribunal API key or provider-specific adapter is needed. Close the journal, run `tribunal review-status < review.ndjson` locally, and inspect its output before choosing to share it. A status summary includes only the schema version, current state and last/next checkpoint; it contains no source, findings, paths or case IDs. Keep the journal itself local.

An assistant can suggest one of three plain labels for the operator to consider:

- `inspect-checkpoint`: an interrupted review needs local inspection.
- `read-local-record`: a record exists and can be read locally.
- `seek-human-review`: ask a person to examine the state.

After inspecting the suggestion, the operator can explicitly record a selected label:

~~~sh
tribunal review-status-note seek-human-review < review.ndjson > status-note.json
~~~

Tribunal revalidates the local journal, refuses unknown labels and labels inconsistent with its current checkpoint, and writes an advisory-only note with the minimal status. It does not parse free-form agent output, run commands, change the journal, determine findings or approve a release. The note has no authority as evidence. This manual workflow does not authenticate a client's subscription or imply a vendor API integration.
