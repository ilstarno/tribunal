# Authorization proof

~~~sh
./tribunal prove-policy < examples/authorization.json
~~~

A model names a finite set of roles and actions. Tenant relationship is one of
`same-tenant` or `cross-tenant`. The required permissions and the modeled
permissions both default to deny. The verifier compares them for every member
of the Cartesian product:

`roles × actions × {same-tenant, cross-tenant}`.

If the two predicates agree on every tuple, they are equal over that finite
domain. A mismatch reports the exact tuple and both decisions. The example
covers eight cases. Tests add an unintended cross-tenant permission and
require a mismatch. The report includes the SHA-256 of the exact model bytes.
Exit 0 establishes equality over the model, exit 3 indicates a mismatch, and
exit 1 indicates invalid input or an execution error.

The modeled permissions are inputs, not automatically extracted from an
application. A result applies only to the policy represented in that file.
To make it evidence about a service, derive the modeled decisions from a
reviewed contract or test observation and keep the service revision alongside
it. The proof does not establish that another reviewer would miss a finding.
