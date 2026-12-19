# Review packages and case evidence

The XML documents under [review metadata](../internal/reviewmeta/) are embedded at build time. The eight package files identify the concern each built-in rule belongs to. The twelve field-group files describe the evidence an export can hold. Packages are not executable policies; the application neither runs XML nor loads XML from the checkout.

The case exporter uses a validated, completed review journal and selects one existing case. It emits all 120 field definitions exactly once. A field is **observed** only when its value is present in the journal or is reproducibly derived from it or the shipped catalog. The source attribute says which. **Not collected** means the journal does not contain enough information; **not applicable** means no package corresponds to the case’s rule ID. Package membership is a classification of the rule ID, not evidence of what originally produced it. A finding remains unverified. Existing JSON and SARIF outputs are unchanged.

The first export populates the case and review identifiers, rule, path and line, recorded reference status, checkpoint schema and terminal stage, and export metadata. It does not infer a parser version, advisory match, product status, exploitability, or a fix from an unverified finding.

## Design references

- [OASIS SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/sarif-v2.1.0-errata01-os.html) separates source coordinates, invocation records, fingerprints, baseline state and suppressions. Case evidence keeps these distinct; it is not another SARIF format.
- [OSV schema](https://ossf.github.io/osv-schema/) distinguishes package identity, version evidence and advisory status. A raw observation does not establish an advisory match.
- [NIST SSDF](https://csrc.nist.gov/pubs/sp/800/218/final) separates remediation and prevention of recurrence. The case schema leaves room for both remediation records and independent follow-up.
- [CISA VEX minimum requirements](https://www.cisa.gov/sites/default/files/2023-04/minimum-requirements-for-vex-508c.pdf) distinguishes product status from the evidence supporting it. The case export does not issue VEX statements.
