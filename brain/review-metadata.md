# Review packages and case evidence

The XML documents under [review metadata](../internal/reviewmeta/) are embedded at build time and structurally validated using the shared XML tree loader. The eight package files identify the concern each built-in rule belongs to. The twelve field-group files describe the evidence an export can hold. Packages are not executable policies; the application neither runs XML nor loads XML from the checkout.

The case exporter uses a validated, completed review journal and selects one existing case. It emits all 120 field definitions exactly once. A field is **observed** only when its value is present in the journal or is reproducibly derived from it or the shipped catalog. The source attribute says which. **Not collected** means the journal does not contain enough information; **not applicable** means no package corresponds to the case’s rule ID. Package membership is a classification of the rule ID, not evidence of what originally produced it. A finding remains unverified. Existing JSON and SARIF outputs are unchanged.

The first export populates the case and review identifiers, rule, path and line, recorded reference status, checkpoint schema and terminal stage, and export metadata. It does not infer a parser version, advisory match, product status, exploitability, or a fix from an unverified finding.

## Validate an export offline

Version 1 uses [W3C XML Schema 1.0](https://www.w3.org/TR/xmlschema-1/). The [schema directory](../schemas/review/v1/) holds separate entry points for the catalog and case record. Both include `common.xsd` by relative path; validation needs no online schema lookup.

```sh
tribunal review-packages > review-catalog.xml
tribunal case-evidence CASE-ID < review.ndjson > case-evidence.xml
xmllint --nonet --noout --schema schemas/review/v1/review-catalog.xsd review-catalog.xml
xmllint --nonet --noout --schema schemas/review/v1/case-evidence.xsd case-evidence.xml
```

The schemas reject unexpected elements or attributes, wrong version tags, unknown kinds and states, and duplicate IDs in a document. They do not enforce the exact catalog field list or bind a value to its kind, state, or source. The Go export constructs those relationships from the packaged catalog and the completed journal; integration tests compare each field to the catalog. For untrusted documents, use a parser with external entities and DTD loading disabled. A conforming document can still contain false claims.

## Design references

- [OASIS SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/sarif-v2.1.0-errata01-os.html) separates source coordinates, invocation records, fingerprints, baseline state and suppressions. Case evidence keeps these distinct; it is not another SARIF format.
- [OSV schema](https://ossf.github.io/osv-schema/) distinguishes package identity, version evidence and advisory status. A raw observation does not establish an advisory match.
- [NIST SSDF](https://csrc.nist.gov/pubs/sp/800/218/final) separates remediation and prevention of recurrence. The case schema leaves room for both remediation records and independent follow-up.
- [CISA VEX minimum requirements](https://www.cisa.gov/sites/default/files/2023-04/minimum-requirements-for-vex-508c.pdf) distinguishes product status from the evidence supporting it. The case export does not issue VEX statements.

## Independently versioned review packages

A package update has its own identifier, schema version and positive content revision. The [external package format](../schemas/review/v1/review-package-update.xsd) is independent of the executable. An example and its checksum are in [packages/review](../packages/review/).

~~~sh
cd packages/review
sha256sum -c advisory-reference-v1.sha256
cd ../..
tribunal inspect-review-package "$(cut -d' ' -f1 packages/review/advisory-reference-v1.sha256)" < packages/review/advisory-reference-v1.xml
~~~

Supply the expected SHA-256 from a trusted distribution channel. Tribunal compares it with the exact input bytes before parsing. This proves a match to the supplied digest, not publisher identity, authenticity, monotonic revision or signature. The package is bounded to 64 KiB; title and scope are required before references, with byte limits and no control characters. The shared XML syntax loader rejects malformed documents, duplicate attributes, unbound namespaces and directives. Semantic validation refuses unknown elements, duplicate references, unknown compiled rule IDs, invalid revisions, and invalid CVE/GHSA identities.

The JSON inspection records the package identity, revision, digest and sorted references, without echoing documentation prose. A package with new public advisory identities can be distributed independently. Use the existing offline advisory snapshot inputs for actual package/version matching, and review the independent data source before relying on it. Inspection never activates a check, replaces the shipped catalog, downloads data or runs instructions. New executable behavior still requires reviewed Go code and regression tests.
