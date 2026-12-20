# Terraform plan checks

`check-terraform-s3` accepts one explicit address and a saved JSON plan on standard input, limited to 8 MiB and 64 levels. It reads untrusted input as data, rejects malformed documents, and reports only a fixed control identifier and status. Never attach raw plan JSON to a report.

The supported input is [Terraform plan format](https://developer.hashicorp.com/terraform/internals/json-format) 1.2, explicitly complete and not errored, with one matching managed `registry.terraform.io/hashicorp/aws` public-access-block resource, no deferred changes, and a single create, update, or no-op action. The checker pairs known planned values with the unknown mask. Only four known true flags satisfy the control. A known false flag violates this scoped policy; otherwise incomplete evidence is indeterminate.

This does not establish live exposure, account-wide controls, plan provenance, or release eligibility. Reports never include address, account data, raw plan values, or arbitrary provider text.

The internal release bridge checks exact plan bytes against a digest supplied by an independently trusted collector, then evaluates that same snapshot. The expected release subject, policy revision, check scope, producer, and observation time must match release requirements. The digest checks byte identity; it does not establish who produced a plan or what commit it describes. The CLI cannot mint release receipts, and no production collector is wired.

A release policy currently supports one S3 resource address for this control because check names must be unique.

## Private Application Load Balancer scheme

The optional `check-terraform-alb-private` command shares the same plan bounds, resource selection, and supported actions. It accepts one managed `aws_lb` address. The resolved `load_balancer_type` must be `application`; a known true `internal` flag satisfies the control and a known false flag violates it. Missing, unresolved, mistyped, or conflicting observations are indeterminate. Public load balancers can be intentional; this check applies only to an explicitly private origin policy.

The [AWS scheme](https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html#load-balancer-scheme) describes the load balancer's addressing. This check does not inspect subnets, security groups, CloudFront attachment, listener policy, or live reachability. It does not issue release receipts.
