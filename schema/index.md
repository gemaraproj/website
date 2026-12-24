---
layout: page
title: Gemara Schemas
nav-title: Schema
description: "The Gemara CUE schemas for every artifact type, how to validate an artifact against them, and their naming standards."
---

Schemas (CUE format) standardize the expression of elements in the model and enable automated interoperability between GRC tools. These schemas provide validation across all layers.

Click on an artifact to view its schema:

<div class="layer-grid">
  <a href="guidancecatalog.html" class="layer-card">
    <span class="layer-badge">Layer 1</span>
    <h3>Guidance Catalog</h3>
    <p>High-level guidance on cybersecurity measures from industry groups and standards bodies.</p>
  </a>

  <a href="vectorcatalog.html" class="layer-card">
    <span class="layer-badge">Layer 1</span>
    <h3>Vector Catalog</h3>
    <p>Attack vectors and techniques used to compromise information systems.</p>
  </a>

  <a href="principlecatalog.html" class="layer-card">
    <span class="layer-badge">Layer 1</span>
    <h3>Principle Catalog</h3>
    <p>Foundational values that guide governance, design, and operational decisions.</p>
  </a>

  <a href="controlcatalog.html" class="layer-card">
    <span class="layer-badge">Layer 2</span>
    <h3>Control Catalog</h3>
    <p>Technology-specific, threat-informed security controls for protecting information systems.</p>
  </a>

  <a href="capabilitycatalog.html" class="layer-card">
    <span class="layer-badge">Layer 2</span>
    <h3>Capability Catalog</h3>
    <p>Technology capabilities that can be leveraged to implement security controls.</p>
  </a>

  <a href="threatcatalog.html" class="layer-card">
    <span class="layer-badge">Layer 2</span>
    <h3>Threat Catalog</h3>
    <p>Threats mapped to technology capabilities and security controls.</p>
  </a>

  <a href="riskcatalog.html" class="layer-card">
    <span class="layer-badge">Layer 3</span>
    <h3>Risk Catalog</h3>
    <p>Organizational risk categories, severity levels, and risk appetite definitions.</p>
  </a>

  <a href="policy.html" class="layer-card">
    <span class="layer-badge">Layer 3</span>
    <h3>Policy</h3>
    <p>Risk-informed guidance tailored to your organization's specific needs and risk appetite.</p>
  </a>

  <a href="evaluationlog.html" class="layer-card">
    <span class="layer-badge">Layer 5</span>
    <h3>Evaluation Log</h3>
    <p>Inspection of code, configurations, and deployments against policies and controls.</p>
  </a>

  <a href="enforcementlog.html" class="layer-card">
    <span class="layer-badge">Layer 6</span>
    <h3>Enforcement Log</h3>
    <p>Prevention or remediation based on assessment findings.</p>
  </a>

  <a href="auditlog.html" class="layer-card">
    <span class="layer-badge">Layer 7</span>
    <h3>Audit Log</h3>
    <p>Review of organizational policy and conformance.</p>
  </a>

  <a href="mappingdocument.html" class="layer-card">
    <span class="layer-badge">Cross-layer</span>
    <h3>Mapping Document</h3>
    <p>Standalone mappings that document relationships between artifacts in any layer.</p>
  </a>

  <a href="lexicon.html" class="layer-card">
    <span class="layer-badge">Cross-layer</span>
    <h3>Lexicon</h3>
    <p>Shared vocabulary of defined terms referenced across artifacts.</p>
  </a>
</div>

**[Browse all schemas in the CUE Central Registry →](https://registry.cue.works/docs/github.com/gemaraproj/gemara)**

## Type Index

Every type in the specification, grouped by reference page. Select a type to jump straight to its definition:

<!-- SCHEMA_LIST_START -->

<div class="type-index">
<section class="type-row">
<div class="type-row-label">
<h3><a href="base.html">Aliases &amp; Base Types</a></h3>
</div>
<div class="type-list">
<a class="type-link" href="base.html#contact">Contact</a>
<a class="type-link" href="base.html#entity">Entity</a>
<a class="type-link" href="base.html#actor">Actor</a>
<a class="type-link" href="base.html#resource">Resource</a>
<a class="type-link" href="base.html#entitytype">EntityType</a>
<a class="type-link" href="base.html#email">Email</a>
<a class="type-link" href="base.html#datetime">Datetime</a>
<a class="type-link" href="base.html#group">Group</a>
<a class="type-link" href="base.html#raci">RACI</a>
<a class="type-link" href="base.html#lifecycle">Lifecycle</a>
<a class="type-link" href="base.html#catalog">Catalog</a>
<a class="type-link" href="base.html#log">Log</a>
<a class="type-link" href="base.html#artifacttype">ArtifactType</a>
<a class="type-link" href="base.html#entrytype">EntryType</a>
<a class="type-link" href="base.html#confidencelevel">ConfidenceLevel</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="metadata.html">Metadata</a></h3>
</div>
<div class="type-list">
<a class="type-link" href="metadata.html#metadata">Metadata</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="mapping-inline.html">Mapping Primitives</a></h3>
</div>
<div class="type-list">
<a class="type-link" href="mapping-inline.html#mappingreference">MappingReference</a>
<a class="type-link" href="mapping-inline.html#artifactmapping">ArtifactMapping</a>
<a class="type-link" href="mapping-inline.html#multientrymapping">MultiEntryMapping</a>
<a class="type-link" href="mapping-inline.html#entrymapping">EntryMapping</a>
<a class="type-link" href="mapping-inline.html#evidencemapping">EvidenceMapping</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="guidancecatalog.html">Guidance Catalog</a></h3>
<span>Layer 1</span>
</div>
<div class="type-list">
<a class="type-link" href="guidancecatalog.html#guidancecatalog">GuidanceCatalog</a>
<a class="type-link" href="guidancecatalog.html#guidancetype">GuidanceType</a>
<a class="type-link" href="guidancecatalog.html#guideline">Guideline</a>
<a class="type-link" href="guidancecatalog.html#statement">Statement</a>
<a class="type-link" href="guidancecatalog.html#rationale">Rationale</a>
<a class="type-link" href="guidancecatalog.html#exemption">Exemption</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="vectorcatalog.html">Vector Catalog</a></h3>
<span>Layer 1</span>
</div>
<div class="type-list">
<a class="type-link" href="vectorcatalog.html#vectorcatalog">VectorCatalog</a>
<a class="type-link" href="vectorcatalog.html#vector">Vector</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="principlecatalog.html">Principle Catalog</a></h3>
<span>Layer 1</span>
</div>
<div class="type-list">
<a class="type-link" href="principlecatalog.html#principlecatalog">PrincipleCatalog</a>
<a class="type-link" href="principlecatalog.html#principle">Principle</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="controlcatalog.html">Control Catalog</a></h3>
<span>Layer 2</span>
</div>
<div class="type-list">
<a class="type-link" href="controlcatalog.html#controlcatalog">ControlCatalog</a>
<a class="type-link" href="controlcatalog.html#control">Control</a>
<a class="type-link" href="controlcatalog.html#assessmentrequirement">AssessmentRequirement</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="capabilitycatalog.html">Capability Catalog</a></h3>
<span>Layer 2</span>
</div>
<div class="type-list">
<a class="type-link" href="capabilitycatalog.html#capabilitycatalog">CapabilityCatalog</a>
<a class="type-link" href="capabilitycatalog.html#capability">Capability</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="threatcatalog.html">Threat Catalog</a></h3>
<span>Layer 2</span>
</div>
<div class="type-list">
<a class="type-link" href="threatcatalog.html#threatcatalog">ThreatCatalog</a>
<a class="type-link" href="threatcatalog.html#threat">Threat</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="riskcatalog.html">Risk Catalog</a></h3>
<span>Layer 3</span>
</div>
<div class="type-list">
<a class="type-link" href="riskcatalog.html#riskcatalog">RiskCatalog</a>
<a class="type-link" href="riskcatalog.html#riskcategory">RiskCategory</a>
<a class="type-link" href="riskcatalog.html#severity">Severity</a>
<a class="type-link" href="riskcatalog.html#riskappetite">RiskAppetite</a>
<a class="type-link" href="riskcatalog.html#risk">Risk</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="policy.html">Policy</a></h3>
<span>Layer 3</span>
</div>
<div class="type-list">
<a class="type-link" href="policy.html#policy">Policy</a>
<a class="type-link" href="policy.html#scope">Scope</a>
<a class="type-link" href="policy.html#dimensions">Dimensions</a>
<a class="type-link" href="policy.html#imports">Imports</a>
<a class="type-link" href="policy.html#implementationplan">ImplementationPlan</a>
<a class="type-link" href="policy.html#implementationdetails">ImplementationDetails</a>
<a class="type-link" href="policy.html#risks">Risks</a>
<a class="type-link" href="policy.html#mitigatedrisk">MitigatedRisk</a>
<a class="type-link" href="policy.html#acceptedrisk">AcceptedRisk</a>
<a class="type-link" href="policy.html#adherence">Adherence</a>
<a class="type-link" href="policy.html#assessmentplan">AssessmentPlan</a>
<a class="type-link" href="policy.html#acceptedmethod">AcceptedMethod</a>
<a class="type-link" href="policy.html#modetype">ModeType</a>
<a class="type-link" href="policy.html#methodtype">MethodType</a>
<a class="type-link" href="policy.html#evaluationmethodtype">EvaluationMethodType</a>
<a class="type-link" href="policy.html#enforcementmethodtype">EnforcementMethodType</a>
<a class="type-link" href="policy.html#parameter">Parameter</a>
<a class="type-link" href="policy.html#guidanceimport">GuidanceImport</a>
<a class="type-link" href="policy.html#catalogimport">CatalogImport</a>
<a class="type-link" href="policy.html#constraint">Constraint</a>
<a class="type-link" href="policy.html#assessmentrequirementmodifier">AssessmentRequirementModifier</a>
<a class="type-link" href="policy.html#modtype">ModType</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="mappingdocument.html">Mapping Document</a></h3>
</div>
<div class="type-list">
<a class="type-link" href="mappingdocument.html#mappingdocument">MappingDocument</a>
<a class="type-link" href="mappingdocument.html#mapping">Mapping</a>
<a class="type-link" href="mappingdocument.html#mappingtarget">MappingTarget</a>
<a class="type-link" href="mappingdocument.html#typedmapping">TypedMapping</a>
<a class="type-link" href="mappingdocument.html#relationshiptype">RelationshipType</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="lexicon.html">Lexicon</a></h3>
</div>
<div class="type-list">
<a class="type-link" href="lexicon.html#lexicon">Lexicon</a>
<a class="type-link" href="lexicon.html#lexiconterm">LexiconTerm</a>
<a class="type-link" href="lexicon.html#lexiconreference">LexiconReference</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="evaluationlog.html">Evaluation Log</a></h3>
<span>Layer 5</span>
</div>
<div class="type-list">
<a class="type-link" href="evaluationlog.html#evaluationlog">EvaluationLog</a>
<a class="type-link" href="evaluationlog.html#controlevaluation">ControlEvaluation</a>
<a class="type-link" href="evaluationlog.html#assessmentlog">AssessmentLog</a>
<a class="type-link" href="evaluationlog.html#assessmentstep">AssessmentStep</a>
<a class="type-link" href="evaluationlog.html#result">Result</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="enforcementlog.html">Enforcement Log</a></h3>
<span>Layer 6</span>
</div>
<div class="type-list">
<a class="type-link" href="enforcementlog.html#enforcementlog">EnforcementLog</a>
<a class="type-link" href="enforcementlog.html#actionresult">ActionResult</a>
<a class="type-link" href="enforcementlog.html#enforcementstep">EnforcementStep</a>
<a class="type-link" href="enforcementlog.html#justification">Justification</a>
<a class="type-link" href="enforcementlog.html#assessmentfinding">AssessmentFinding</a>
<a class="type-link" href="enforcementlog.html#disposition">Disposition</a>
</div>
</section>
<section class="type-row">
<div class="type-row-label">
<h3><a href="auditlog.html">Audit Log</a></h3>
<span>Layer 7</span>
</div>
<div class="type-list">
<a class="type-link" href="auditlog.html#auditlog">AuditLog</a>
<a class="type-link" href="auditlog.html#resulttype">ResultType</a>
<a class="type-link" href="auditlog.html#auditresult">AuditResult</a>
<a class="type-link" href="auditlog.html#recommendation">Recommendation</a>
<a class="type-link" href="auditlog.html#evidence">Evidence</a>
<a class="type-link" href="auditlog.html#evidencetype">EvidenceType</a>
</div>
</section>
</div>

<!-- SCHEMA_LIST_END -->

### Validation with CUE

```bash
# Install CUE
go install cuelang.org/go/cmd/cue@v0.15.4

# Validate a control catalog using the ControlCatalog definition
cue vet -c -d '#ControlCatalog' github.com/gemaraproj/gemara@v1.6.0 your-controls.yaml
```

## Architecture Decisions

Significant changes start as enhancement proposals in the [enhancements repository](https://github.com/gemaraproj/enhancements). When maintainers choose between options, they record the choice as an [Architecture Decision Record (ADR)](https://github.com/gemaraproj/enhancements/tree/main/decisions) in the same repository.

## Schema Standards

Schemas follow these naming standards:

| Layer | Category    | Atomic Unit (Interactive) | Atomic Unit (Defensive) | Collection (Interactive) | Collection (Defensive) |
|:------|:------------|:--------------------------|:------------------------|:-------------------------|:-----------------------|
| 1     | Definition  | Vector                    | Guideline               | Vector Catalog           | Guidance Catalog       |
| 2     | Definition  | Threat                    | Control                 | Threat Catalog           | Control Catalog        |
| 3     | Definition  | Risk                      | Policy                  | Risk Catalog             | —                      |
| 4     | —           | —                         | —                       | —                        | —                      |
| 5     | Measurement | Control Evaluation        | Control Evaluation      | Evaluation Log           | Evaluation Log         |
| 6     | Measurement | Action Result             | Action Result           | Enforcement Log          | Enforcement Log        |
| 7     | Measurement | —                         | Audit Result            | —                        | Audit Log              |

**Note:** "—" indicates no planned schema implementation.

The table shows the paired artifacts in each layer. Layer 1 also has the Principle Catalog (atomic unit: Principle), and Layer 2 the Capability Catalog (atomic unit: Capability).

**Naming conventions**:
- **Definition layers (1-3)**: Collections of atomic units are called **Catalogs**
- **Measurement layers (5-7)**: Collections of atomic units are called **Logs**

## Versioning and Maintenance

The specification and the SDKs keep separate [SemVer](https://semver.org/) lifecycles, and each schema moves from Experimental to Stable to Deprecated on its own. The full policy is on the [Versioning and lifecycle](../reference/versioning/) page.

## Contributing

The Schemas evolve based on community needs. If you find an error or have suggestions for a schema improvement, open a [GitHub Issue](https://github.com/gemaraproj/gemara/issues) or raise your suggestion on a [community](/community) meeting.

See the [Contributing Guide](https://github.com/gemaraproj/gemara/blob/main/CONTRIBUTING.md) for details.

## Relationship to Other Components

### [The Model](../model)
The Model is published separately and provides the conceptual foundation. These CUE schemas are an implementation of the model, with each schema corresponding to a layer in the model.

### [The SDKs](../sdk/)
SDKs support programmatic access to Gemara documents. SDK types are generated from these schemas, ensuring consistency between validation and programmatic access.

## Questions or Feedback

For questions about versioning strategy or to propose changes:

* Open an issue on [GitHub](https://github.com/gemaraproj/gemara/issues)
* Discuss in the [OpenSSF Slack #gemara channel](https://openssf.slack.com/archives/C09A9PP765Q)
* Attend the [biweekly Gemara meeting](https://calendar.google.com/calendar/u/0?cid=czYzdm9lZmhwNWk5cGZsdGI1cTY3bmdwZXNAZ3JvdXAuY2FsZW5kYXIuZ29vZ2xlLmNvbQ)
