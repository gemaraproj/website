---
layout: page
title: Risk Catalog Guide
description: Step-by-step guide to creating Gemara-compatible risk catalogs
redirect_from:
  - /tutorials/policy/risk-catalog-guide.html
---

## What This Is

This guide walks through creating a **Risk Catalog** using the [Gemara](https://gemara.openssf.org/) project. The document conforms to `#RiskCatalog` in [riskcatalog.cue](https://github.com/gemaraproj/gemara/blob/main/riskcatalog.cue) and the published [Risk Catalog schema](https://gemara.openssf.org/schema/riskcatalog.html). Examples use `gemara-version: "1.6.0"` to match the [v1.6.0](https://github.com/gemaraproj/gemara/releases/tag/v1.6.0) specification release; adjust if you target a different Gemara version.

**The basic idea:** A Risk Catalog is a structured list of **[risks](../../model/02-definitions.html#risk)** that might affect an organization, system, or service. You organize them into **groups** (schema type `#RiskCategory`) that express how much risk you are willing to carry (risk appetite) and optionally cap how bad a single risk in that group can be (**max-severity**). Each risk has an assessed **severity** and can point to Layer 2 **[threats](../../model/02-definitions.html#threat)** so mitigations and policies stay traceable to threat catalogs. Optionally, **`rank`** records a total order among risks in this catalog (for example when several share the same severity); see Step 2.

In technical terms:
* **[Risk catalogs](../../model/02-definitions.html#risk-catalog)** declare `metadata` (including `type: RiskCatalog`), **groups** as `#RiskCategory` (id, title, description, `#RiskAppetite` appetite, optional `#Severity` max-severity), and **[risks](../../model/02-definitions.html#risk)** (`#Risk`) with required id, title, description, `group`, and `severity`, plus optional **`rank`**, owner (`#RACI`), impact, and `threats` (`#MultiEntryMapping` from [mapping_inline.cue](https://github.com/gemaraproj/gemara/blob/main/mapping_inline.cue)).
* **When the catalog lists any risks**, the schema requires at least one group (`groups` becomes required in that case).
* **Groups** use appetite values `Minimal`, `Low`, `Moderate`, or `High` and optional group-level **max-severity** (`Low`, `Medium`, `High`, `Critical`).
* **Risks** use **severity** at the same scale (`Low` through `Critical`). Optional **`rank`** is an integer; **lower values mean higher relative importance** among risks that set `rank`. Each `rank` value must be **unique** among risks that specify it (partial ranking is allowed: risks without `rank` are unconstrained). Links under `threats` use the same multi-entry mapping pattern as control and threat catalogs; every outer `reference-id` must match an id in `metadata.mapping-references`.

This exercise produces a risk catalog that you can reference from a [Policy](../policy/) when documenting mitigated and accepted risks.

The example risks in this guide are drawn from the same scope as the [Threat Assessment Guide](../threat-assessment/): the container management tool (SEC.SLAM.CM) and the CCC Core catalog. They correspond to the imported threat **TH14** (Older Resource Versions are Used) and the custom threat **SEC.SLAM.CM.THR01** (Container Image Tampering or Poisoning) defined there.

## Walkthrough

Each step explains only the fields it needs. For every field and its type, see the [Risk Catalog schema](../../schema/riskcatalog.html).

### Step 0: Metadata and mapping-references

Set `title` and `metadata`. Set `metadata.type` to `RiskCatalog` and fill in the usual Gemara metadata fields (`id`, `gemara-version`, `description`, `author`, and optional `version`). Include `mapping-references` for every external threat catalog (or other document) you reference in risks under `threats` (by `reference-id`): each `reference-id` used there must match one of its ids.

**Example (YAML):**

```yaml
title: "Organization Risk Catalog for Cloud and Container Workloads"
metadata:
  id: "org-risk-catalog-001"
  type: RiskCatalog
  gemara-version: "1.6.0"
  description: "Risks relevant to cloud and container management; threats linked to CCC Core and the SEC.SLAM.CM.THR threat catalog."
  version: "1.0.0"
  author:
    id: security-team
    name: "Security Team"
    type: Human
  mapping-references:
    - id: CCC.Core.Threats
      title: CCC Core Threats
      version: v2026.11
      url: https://hub.grc.store/v1/catalogs/finos-ccc/ccc.core.threats/versions/v2026.11
      description: Common cloud threats from the FINOS Common Cloud Controls Core catalog.
    - id: "SEC.SLAM.CM.THR"
      title: "Container Management Tool Security Threat Catalog"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/threat-assessment/threat-catalog.yaml"
      description: "Threat catalog from the Threat Assessment Guide (SEC.SLAM.CM.THR)."
```


### Step 1: Groups (risk categories)

Define at least one **group** when the catalog has risks. In CUE these are `#RiskCategory` values (embedded `#Group` plus appetite). Groups classify risks and set appetite boundaries. Each group needs an `id` (risks use it in their `group` field), a `title` and a `description`, plus:

| Field | What to put there |
|-------|-------------------|
| `appetite` | Required. The acceptable level of risk: `Minimal`, `Low`, `Moderate` or `High` |
| `max-severity` | Optional. The highest severity allowed in this group: `Low`, `Medium`, `High` or `Critical` |

**Example (YAML):**

```yaml
groups:
  - id: "infrastructure"
    title: "Infrastructure and Operations"
    description: "Risks related to cloud infrastructure, container platforms, and operational security."
    appetite: "Low"
    max-severity: "High"
  - id: "data"
    title: "Data and Privacy"
    description: "Risks related to data exposure, residency, and compliance."
    appetite: "Minimal"
    max-severity: "Low"
```


### Step 2: Risks

Define **[risks](../../model/02-definitions.html#risk)** with required fields and optional links to Layer 2 threats and RACI owner. Each risk must reference a group id defined in Step 1. When a group sets **`max-severity`**, keep the risk’s **`severity`** at or below that cap so the catalog stays internally consistent (otherwise the risk sits outside the category’s stated tolerance).

Each risk needs an `id` (policies use it to reference the risk), a `title`, a `description` of the scenario, and a `group` from Step 1. The fields that need a decision:

| Field | What to put there |
|-------|-------------------|
| `severity` | Required. `Low`, `Medium`, `High` or `Critical` |
| `rank` | Optional. An integer for ordering within the catalog; **lower = more important**, unique among risks that set it. Omit it when severity alone is enough. |
| `owner` | Optional. RACI roles (responsible, accountable, consulted, informed) for this risk |
| `threats` | Optional. Links to Layer 2 threat entries (see below) |

For `threats`, use the same structure as in control and threat catalogs: a list of `#MultiEntryMapping` values. Each item has a `reference-id` (must match a `mapping-references` id) and `entries` (nested `#ArtifactMapping` rows). Each entry uses `reference-id` for the threat id in that catalog and optional `remarks`.

**Example (YAML):**

```yaml
risks:
  - id: "R01"
    title: "Older or Compromised Container Images in Use"
    description: "Mutable image tags or lack of verification can lead to pulling stale or compromised images, increasing supply chain and runtime risk."
    group: "infrastructure"
    severity: "High"
    rank: 2
    impact: "Supply chain compromise, unauthorized code execution, or data exfiltration."
    owner:
      responsible:
        - name: "Platform Engineering"
          affiliation: "Engineering"
      accountable:
        - name: "CISO"
          affiliation: "Security"
    threats:
      - reference-id: CCC.Core.Threats
        entries:
          - reference-id: CCC.Core.TH14
            remarks: "Mutable tags and unpinned references let workloads pull outdated container images with known vulnerabilities."
  - id: "R02"
    title: "Container Image Tampering or Poisoning"
    description: "Images may be tampered with in transit or at rest, or built from poisoned dependencies or build pipelines."
    group: "infrastructure"
    severity: "High"
    rank: 1
    threats:
      - reference-id: CCC.Core.Threats
        entries:
          - reference-id: CCC.Core.TH14
            remarks: "Outdated base images and unpatched build dependencies widen the exposure to poisoned builds."
      - reference-id: "SEC.SLAM.CM.THR"
        entries:
          - reference-id: "SEC.SLAM.CM.THR01"
            remarks: "Unverified image digests allow modified or malicious images to enter deployment pipelines undetected."
```


### Step 3: Validation

The catalog must validate against `#RiskCatalog` in [riskcatalog.cue](https://github.com/gemaraproj/gemara/blob/main/riskcatalog.cue) (see also the [Risk Catalog schema](https://gemara.openssf.org/schema/riskcatalog.html) on the site). Validate with CUE:

**Validation commands:**

Using the **published** module:

```bash
go install cuelang.org/go/cmd/cue@v0.15.4
cue vet -c -d '#RiskCatalog' github.com/gemaraproj/gemara@v1.6.0 your-risk-catalog.yaml
```

No output means the artifact is valid. Swap `@v1.6.0` for `@latest` to validate against the newest published schema.

Fix any errors (e.g. missing required fields, risks present without `groups`, invalid `group` reference, severity or appetite not in allowed enums, **duplicate `rank` values** among risks that set `rank`, or a `threats` outer `reference-id` not listed in `metadata.mapping-references`) so the catalog is schema-valid.


## Minimal Full Example

A complete, schema-valid example is in [risk-catalog-example.yaml](risk-catalog-example.yaml) in this directory. The following matches that file (omit optional sections such as `rank`, `owner`, `impact`, or `threats` in your own catalogs if you do not need them). Both align with `#RiskCatalog` in [riskcatalog.cue](https://github.com/gemaraproj/gemara/blob/main/riskcatalog.cue).

```yaml
# Organization Risk Catalog for Cloud and Container Workloads (Layer 3)
# Conforms to Gemara #RiskCatalog (riskcatalog.cue).
# gemara-version: v1.6.0 — https://github.com/gemaraproj/gemara/releases/tag/v1.6.0
# Risks drawn from Threat Assessment Guide: CCC Core (CCC.Core.TH14) and SEC.SLAM.CM.THR (SEC.SLAM.CM.THR01).
title: "Organization Risk Catalog for Cloud and Container Workloads"
metadata:
  id: "org-risk-catalog-001"
  type: RiskCatalog
  gemara-version: "1.6.0"
  description: "Risks relevant to cloud and container management; threats linked to CCC Core and the SEC.SLAM.CM.THR threat catalog."
  version: "1.0.0"
  author:
    id: security-team
    name: "Security Team"
    type: Human
  mapping-references:
    - id: CCC.Core.Threats
      title: CCC Core Threats
      version: v2026.11
      url: https://hub.grc.store/v1/catalogs/finos-ccc/ccc.core.threats/versions/v2026.11
      description: Common cloud threats from the FINOS Common Cloud Controls Core catalog.
    - id: "SEC.SLAM.CM.THR"
      title: "Container Management Tool Security Threat Catalog"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/threat-assessment/threat-catalog.yaml"
      description: "Threat catalog from the Threat Assessment Guide (SEC.SLAM.CM.THR)."

groups:
  - id: "infrastructure"
    title: "Infrastructure and Operations"
    description: "Risks related to cloud infrastructure, container platforms, and operational security."
    appetite: "Low"
    max-severity: "High"
  - id: "data"
    title: "Data and Privacy"
    description: "Risks related to data exposure, residency, and compliance."
    appetite: "Minimal"
    max-severity: "Low"

risks:
  - id: "R01"
    title: "Older or Compromised Container Images in Use"
    description: "Mutable image tags or lack of verification can lead to pulling stale or compromised images, increasing supply chain and runtime risk."
    group: "infrastructure"
    severity: "High"
    rank: 2
    impact: "Supply chain compromise, unauthorized code execution, or data exfiltration."
    owner:
      responsible:
        - name: "Platform Engineering"
          affiliation: "Engineering"
      accountable:
        - name: "CISO"
          affiliation: "Security"
    threats:
      - reference-id: CCC.Core.Threats
        entries:
          - reference-id: CCC.Core.TH14
            remarks: "Mutable tags and unpinned references let workloads pull outdated container images with known vulnerabilities."
  - id: "R02"
    title: "Container Image Tampering or Poisoning"
    description: "Images may be tampered with in transit or at rest, or built from poisoned dependencies or build pipelines."
    group: "infrastructure"
    severity: "High"
    rank: 1
    threats:
      - reference-id: CCC.Core.Threats
        entries:
          - reference-id: CCC.Core.TH14
            remarks: "Outdated base images and unpatched build dependencies widen the exposure to poisoned builds."
      - reference-id: "SEC.SLAM.CM.THR"
        entries:
          - reference-id: "SEC.SLAM.CM.THR01"
            remarks: "Unverified image digests allow modified or malicious images to enter deployment pipelines undetected."
```


## What's Next

- Reference this risk catalog from a **Policy** document using `metadata.mapping-references`, `risks.mitigated`, and `risks.accepted`. For residual-risk acceptance, `target-id` points to the matching mitigated entry; see [Step 4: Risk decisions in the Policy Guide](../policy/#step-4-risk-decisions) and the `risks` section of the [Policy schema](https://gemara.openssf.org/schema/policy.html).
- Use **Layer 5** evaluations to assess whether controls and implementations address the threats linked to these risks.
- Use **Layer 7** audit and continuous monitoring to review risk posture and policy effectiveness.
