# Terraform plan checks

`check-terraform-s3` accepts one explicit address and a saved JSON plan on standard input, limited to 8 MiB and 64 levels. It reads untrusted input as data, rejects malformed documents, and reports only a fixed control identifier and status. Never attach raw plan JSON to a report.

The supported input is [Terraform plan format](https://developer.hashicorp.com/terraform/internals/json-format) 1.2, explicitly complete and not errored, with one matching managed `registry.terraform.io/hashicorp/aws` public-access-block resource, no deferred changes, and a single create, update, or no-op action. The checker pairs known planned values with the unknown mask. Only four known true flags satisfy the control. A known false flag violates this scoped policy; otherwise incomplete evidence is indeterminate.

This does not establish live exposure, account-wide controls, plan provenance, or release eligibility. Reports never include address, account data, raw plan values, or arbitrary provider text.

The internal release bridge checks exact plan bytes against a digest supplied by an independently trusted collector, then evaluates that same snapshot. The expected release subject, policy revision, check scope, producer, and observation time must match release requirements. The digest checks byte identity; it does not establish who produced a plan or what commit it describes. The CLI cannot mint release receipts, and no production collector is wired.

A release policy currently supports one S3 resource address for this control because check names must be unique.

## Private Application Load Balancer scheme

The optional `check-terraform-alb-private` command shares the same plan bounds, resource selection, and supported actions. It accepts one managed `aws_lb` address. The resolved `load_balancer_type` must be `application`; a known true `internal` flag satisfies the control and a known false flag violates it. Missing, unresolved, mistyped, or conflicting observations are indeterminate. Public load balancers can be intentional; this check applies only to an explicitly private origin policy.

The [AWS scheme](https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html#load-balancer-scheme) describes the load balancer's addressing. This check does not inspect subnets, security groups, CloudFront attachment, listener policy, or live reachability. It does not issue release receipts.

## Azure Storage public network setting

The Azure check uses the same plan bounds and resource selection, with one managed `azurerm_storage_account` from `registry.terraform.io/hashicorp/azurerm`. An explicitly known false `public_network_access_enabled` satisfies this control; true violates it. Missing, mistyped, unknown, or conflicting values are indeterminate. Any presence of the newer `public_network_access` field in planned or unknown values makes this boolean-only check indeterminate. Other flags cannot substitute for this evidence.

See the [AzureRM v4.54.0 storage-account schema](https://registry.terraform.io/providers/hashicorp/azurerm/4.54.0/docs/resources/storage_account), [the newer enum change](https://github.com/hashicorp/terraform-provider-azurerm/pull/33292), and [Azure Files network endpoint behavior](https://learn.microsoft.com/azure/storage/files/storage-files-networking-endpoints). The plan does not prove private endpoints, DNS, exceptions, deployed reachability, or anonymous access policy, and the checker issues no release receipt.

## RDS instance public access

~~~sh
tribunal check-terraform-rds-private 'module.orders.aws_db_instance.writer[0]' < plan.json
~~~

Use this check for an RDS DB instance whose intended policy disables public access. The address must select exactly one managed `aws_db_instance` from the HashiCorp AWS provider. For a complete supported plan, known false `publicly_accessible` satisfies the policy and known true violates it. Unknown, missing, mistyped, or conflicting values are indeterminate. The checker does not apply a provider default to an omitted or null value. Delete-only and replacement actions are outside the current plan profile.

The [Terraform AWS resource](https://registry.terraform.io/providers/hashicorp/aws/6.12.0/docs/resources/db_instance) defines the Boolean. [AWS documents public and private access](https://docs.aws.amazon.com/AmazonRDS/latest/gettingstartedguide/security-public-private.html) separately from other network controls. Tribunal reads only the saved declaration: no cluster coverage, account contact, credentials, connectivity judgment, or release receipt.

## Cloud Run service ingress

~~~sh
tribunal check-terraform-cloud-run-internal 'module.services.google_cloud_run_v2_service.orders[0]' < plan.json
~~~

Use this control for a Cloud Run v2 service whose intended policy is internal-only ingress. Exactly one managed `google_cloud_run_v2_service` must match the address and the HashiCorp Google provider namespace. This profile does not include the beta provider or Cloud Run v1 resources.

- `INGRESS_TRAFFIC_INTERNAL_ONLY` satisfies the control.
- `INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER` and `INGRESS_TRAFFIC_ALL` violate this policy. Load-balancer ingress can be intentional, but it is not internal-only.
- Missing, null, unrecognized, or unresolved values are indeterminate. No default is inferred, and an unknown marker takes precedence over a literal.

The [Google provider v7.27.0 schema](https://registry.terraform.io/providers/hashicorp/google/7.27.0/docs/resources/cloud_run_v2_service) defines the values. [Google Cloud documents what counts as internal](https://docs.cloud.google.com/run/docs/securing/ingress) and when the load-balancer mode admits traffic from an external Application Load Balancer. Tribunal interprets a saved declaration only. It does not look up a running service, evaluate invoker IAM, verify network paths, or issue release receipts.

## Azure Key Vault public network setting

~~~sh
tribunal check-terraform-azure-key-vault-network 'module.secrets.azurerm_key_vault.service[0]' < plan.json
~~~

Choose this policy when the selected managed `azurerm_key_vault` should have its public network setting disabled. In a complete supported plan, a known Boolean false in `public_network_access_enabled` satisfies the policy; true violates it. Missing, null, mistyped, and marked-unknown values are indeterminate. A firewall rule is not a substitute for this setting. The control applies to the vault resource, not its keys, secrets, or data sources.

The [AzureRM v4.55.0 resource schema](https://github.com/hashicorp/terraform-provider-azurerm/blob/v4.55.0/internal/services/keyvault/key_vault_resource.go#L178-L182) defines the Boolean. Tribunal does not infer the provider default. [Azure documents that trusted-service bypass can continue when public network access is disabled](https://learn.microsoft.com/en-us/azure/key-vault/general/network-security). The report does not establish private endpoint use, firewall or perimeter policy, IAM, effective access, or release eligibility.

## SQS-owned-key encryption

~~~sh
tribunal check-terraform-sqs-managed-sse 'module.jobs.aws_sqs_queue.events[0]' < plan.json
~~~

Choose this control for one managed `aws_sqs_queue` whose policy requires SQS-owned keys. In a supported plan, the known value `sqs_managed_sse_enabled: true` satisfies that policy and `false` violates it only when no KMS key is planned. Missing or unresolved mode, a nonempty or unresolved KMS key, and contradictory settings are indeterminate; nothing is inferred from a provider or AWS default.

The [HashiCorp AWS v6.12.0 schema](https://github.com/hashicorp/terraform-provider-aws/blob/v6.12.0/internal/service/sqs/queue.go#L152-L157) makes the SQS flag optional and computed, so a known planned value need not be a literal in the source. [AWS supports one server-side mode per queue](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_CreateQueue.html). A KMS-configured queue is outside this named check, not an unencrypted finding. The command does not return the key, validate its policy, verify deployed encryption, or issue release receipts.

## EC2 instance metadata

~~~sh
tribunal check-terraform-ec2-imdsv2 'module.compute.aws_instance.worker[0]' < plan.json
~~~

Use this policy for one managed `aws_instance` that must not allow tokenless access to instance metadata. A known disabled metadata endpoint or a known enabled endpoint with `http_tokens: required` satisfies the policy. A known enabled endpoint with `http_tokens: optional` violates it. Tokens are irrelevant to this policy when the endpoint is known disabled.

Read only the selected resource’s single planned `metadata_options` block and its matching Terraform unknown mask. Missing, unknown, malformed, or ambiguous evidence for a required setting is indeterminate. An unknown block or endpoint never passes, even with a known-looking token setting. This check does not inherit values from a launch template, account, or AMI, or verify an applied instance, access to metadata, or release eligibility.

The [HashiCorp AWS v6.12.0 schema](https://github.com/hashicorp/terraform-provider-aws/blob/v6.12.0/internal/service/ec2/ec2_instance.go#L552) defines the list block. [AWS documents metadata options and precedence](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/configuring-instance-metadata-options.html), and [Terraform documents planned values and unknown masks](https://developer.hashicorp.com/terraform/internals/json-format#change-representation).

## Coverage by planned control

Each row is a tested inspector for the named resource type and evidence source. A provider, service, or family present in this table is not wholly covered.

| Provider and family | Exact resource type | Control checked | Evidence source |
| --- | --- | --- | --- |
| AWS object storage | `aws_s3_bucket_public_access_block` | Four bucket-level public-access-block flags | Saved Terraform plan |
| AWS application load balancing | `aws_lb` of type `application` | Explicit internal scheme | Saved Terraform plan |
| AWS managed database | `aws_db_instance` | Explicit public accessibility disabled | Saved Terraform plan |
| AWS messaging | `aws_sqs_queue` | Known planned encryption using SQS-owned keys (KMS outside scope) | Saved Terraform plan |
| AWS compute | `aws_instance` | Instance metadata disabled or enabled with required tokens | Saved Terraform plan |
| Azure storage account | `azurerm_storage_account` | Explicit legacy public-network Boolean disabled | Saved Terraform plan |
| Azure secrets management | `azurerm_key_vault` | Explicit public-network Boolean disabled | Saved Terraform plan |
| Google Cloud serverless | `google_cloud_run_v2_service` | Explicit internal-only ingress | Saved Terraform plan |

Live checks have a different evidence boundary; see [the architecture guide](architecture.md#github-configuration-collection). An unlisted resource type is not reviewed by these plan checks.

## Azure Linux App Service HTTPS only

```sh
tribunal check-terraform-azure-web-app-https-only 'module.web.azurerm_linux_web_app.portal[0]' < plan.json
```

This checks the planned top-level `https_only` value of one managed `azurerm_linux_web_app`. Known true satisfies the control; known false violates it. Missing, null, mistyped, or masked values are indeterminate. The checker never substitutes a provider default, a neighboring app, or a `site_config` field.

[AzureRM v4.55.0 defines the boolean](https://github.com/hashicorp/terraform-provider-azurerm/blob/v4.55.0/internal/services/appservice/linux_web_app_resource.go#L141-L145), and [Azure describes the HTTP-to-HTTPS setting](https://learn.microsoft.com/en-us/azure/app-service/configure-common). The report does not establish live redirects, TLS versions, certificates, or effective access, and does not cover Windows web apps, slots, or Function Apps.

## Lambda Function URL IAM

```sh
tribunal check-terraform-lambda-url-iam 'module.jobs.aws_lambda_function_url.reconcile[0]' < plan.json
```

When a Function URL is meant to require IAM authentication, select its managed `aws_lambda_function_url` address. Known `authorization_type: "AWS_IAM"` satisfies this setting; known `"NONE"` violates it. Missing, mistyped, masked, or unrecognized values are indeterminate. A Lambda function, permission resource, or another URL cannot supply the value.

[The AWS provider v6.12.0 schema](https://github.com/hashicorp/terraform-provider-aws/blob/v6.12.0/internal/service/lambda/function_url.go#L42-L46) requires this enum. [AWS documents both modes and the role of resource policies](https://docs.aws.amazon.com/lambda/latest/dg/urls-auth.html). `NONE` does not by itself establish anonymous access. The command does not evaluate IAM grants, invoke a URL, contact AWS, or make claims about deployed state.

## List supported settings

Run `tribunal terraform-coverage` to see the exact provider, resource type, applicable mode, settings, and command for each supported check. The catalog also names the compiled test script. It reads no plan, accounts, credentials, or network. The CLI does not need a provider SDK to read this catalog.

The separate `unreviewed_examples` section lists selected resource types without a saved-plan check. It is not a complete inventory of provider services. A resource missing from the catalog has no advertised result. A listed check is not provider-wide support and cannot establish a live configuration. The privately designated ALB check covers application load balancers only, not network, gateway, or classic types.

[The AWS service reference](https://docs.aws.amazon.com/general/latest/gr/aws-service-information.html) lists services independently of this catalog. It is not a list of implemented Tribunal checks.

## Read a saved Lambda Function URL configuration

```sh
tribunal check-aws-lambda-url-config 'arn:aws:lambda:us-east-1:123456789012:function:reconcile:production' < config.json
```

Supply the JSON from an independently obtained [AWS GetFunctionUrlConfig response](https://docs.aws.amazon.com/lambda/latest/api/API_GetFunctionUrlConfig.html). Tribunal checks the exact `FunctionArn`, including any alias, before applying the same `AWS_IAM` / `NONE` decision as the saved-plan command. A missing or unrecognized auth mode is indeterminate. A different ARN or invalid input produces no report.

A saved response is distinct from a Terraform declaration, but this command does not authenticate the response, establish its freshness, evaluate effective IAM, or invoke the URL. It takes up to 64 KiB on standard input, includes neither ARN nor URL in its report, and never reads AWS credentials. Use the Terraform command for planned configuration and this one for the supplied provider-side observation.
