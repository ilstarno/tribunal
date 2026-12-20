# Release decisions

The internal evaluator decides eligibility for one exact repository and lowercase 40-character Git revision. A policy names required checks, their scope and producer, a policy revision, and maximum evidence age. Evaluation uses caller-supplied time. A receipt at exactly the age limit has expired. Receipt order does not change results.

A confirmed defect holds for a fix and preserves other evidence reasons. Missing, duplicate, mismatched, unknown or stale evidence prevents a pass. Source and configuration evidence follow the same contract. A pass means the supplied evidence meets this policy, not that deployment is safe or publication approved.

This package does not collect or authenticate receipts. Callers must establish their provenance before supplying them; field matching is not authentication. There is no CLI, journal integration or native configuration reader in this slice. The candidate-budget gate is unchanged.

The policy revision identifies an immutable check set and evidence age limit. Changing either requires a new revision. This evaluator does not carry forward or close findings across revisions; that requires a separate journal-backed case history.
