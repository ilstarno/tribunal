# Tribunal engineering handbook

Tribunal is a local, report-only security review harness. A review records a finding, what could be checked against the checkout, and what remains unverified. It does not run the application or modify its source.

| Start here | Use this when |
| --- | --- |
| [Architecture](architecture.md) | Changing a package, command, data format, or file boundary. |
| [Decisions](decisions.md) | Revisiting a design choice or considering a new dependency. |
| [Operator guide](../internal/operator/operating.md) | Running the installed tool and recovering from a failed scan. |
| [Client matrix](clients.md) | Verifying compatibility and finding official visual references. |
| [Consultation](consultation.md) | Connecting a local review client or validating proposal handling. |
| [Language coverage](languages.md) | Separating built-in checks from imported findings. |
| [Review packages and case evidence](review-metadata.md) | Interpreting the XML catalog and the evidence states. |
| [Rules](rules.md) | Adding a check or interpreting a finding. |
| [Authorization proof](policy-proof.md) | Checking finite policy rules and interpreting a counterexample. |
| [Business logic](business-logic.md) | Choosing rules from operator answers and evaluating workflow traces and checking which rule families are implemented. |
| [Release decisions](release-decisions.md) | Evaluating revision-bound evidence separately from candidate counts. |
| [Terraform plan checks](terraform-plans.md) | Interpreting cloud control results from saved Terraform plans. |
| [Review comparison](architecture.md#review-comparison) | Comparing recorded coordinates without repeating scans. |
| [HAProxy stats sockets](architecture.md#haproxy-stats-socket-fragments) | Reviewing Unix stats socket declarations without opening sockets. |
| [NGINX fragments](architecture.md#nginx-location-fragments) | Reading one explicit directory-listing declaration offline. |
| [Kubernetes snapshots](architecture.md#kubernetes-deployment-snapshots) | Reading a named Deployment export without cluster access. |
| [Salesforce snapshots](architecture.md#salesforce-permissionset-snapshots) | Checking a named PermissionSet export without org access. |
| [SAP BTP snapshots](architecture.md#sap-btp-subaccount-snapshots) | Checking a named subaccount export without SAP access. |
| [Live configuration checks](architecture.md#github-configuration-collection) | Reviewing the exact read boundaries for GitHub, S3, Azure Storage, Cloud Storage, and Cloudflare Zone Settings. |
| [Interchange formats](interchange.md) | Checking format support by direction and scope. |
| [Verification](verification.md) | Assessing coverage or preparing a promotion. |

The [README](../README.md) is the user guide. [AGENTS.md](../AGENTS.md) gives contributors the rules. The handbook explains design decisions and links to evidence rather than repeating either document.
