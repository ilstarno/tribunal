# Terraform plan checks

`check-terraform-s3` accepts one explicit address and a saved JSON plan on standard input, limited to 8 MiB and 64 levels. It reads untrusted input as data, rejects malformed documents, and reports only a fixed control identifier and status. Never attach raw plan JSON to a report.

The supported input is [Terraform plan format](https://developer.hashicorp.com/terraform/internals/json-format) 1.2, explicitly complete and not errored, with one matching managed `registry.terraform.io/hashicorp/aws` public-access-block resource, no deferred changes, and a single create, update, or no-op action. The checker pairs known planned values with the unknown mask. Only four known true flags satisfy the control. A known false flag violates this scoped policy; otherwise incomplete evidence is indeterminate.

This does not establish live exposure, account-wide controls, plan provenance, or release eligibility. Reports never include address, account data, raw plan values, or arbitrary provider text.
