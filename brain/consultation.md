# Consultation protocol

A developer or coding tool selects one finding. Start `tribunal consult RULE PATH LINE` with stdin and stdout connected as pipes. Read the first newline-delimited JSON object before attempting to write a response.

The request contains `version: 1`, `kind: "review-request"`, a fresh `case` identifier, the finding's `rule`, `path`, and `line`, and review instructions. It does not include source or a journal. The caller owns the choice of model, its permissions, and whether any information is shared.

Send one newline-terminated object. In this example, substitute the exact case identifier from the request:

~~~json
{"version":1,"kind":"review-proposal","case":"<case>","assessment":"likely-issue","explanation":"The setting is explicitly disabled.","proposed_change":"Restore certificate verification.","regression_check":"Rerun the check and test intended certificate trust."}
~~~

Assessment is `likely-issue`, `needs-context`, or `not-an-issue`. Explanation is always required. A likely issue also requires a proposed change and a regression check. Fields are plain text and bounded to 2,048 bytes each. The line limit is 16 KiB. Unknown members and conflicting case identifiers are rejected.

Tribunal answers with `kind: "review-record"` and `status: "needs-human-review"`. A proposed change is not a verified fix. A developer reviews and applies any change separately, then reruns the relevant checks. No commands, patches, uploads, or network calls are executed by this protocol. Caller-side timeouts should cancel an unanswered process.
