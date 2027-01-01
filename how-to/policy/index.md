---
layout: page
title: Organizational Risk & Policy Guide
description: "Step-by-step guide to writing a Gemara-compatible organizational policy that scopes, imports and adheres to catalogs."
redirect_from:
  - /tutorials/policy/policy-guide.html
---

## What This Is

This guide walks through creating a **[Policy Document](../../model/02-definitions.html#policy)** using the [Gemara](https://gemara.openssf.org/) project. The document conforms to the Policy Definition in [`policy.cue`](https://github.com/gemaraproj/gemara/blob/main/policy.cue).

Terms to know:
* **RACI**: Who is responsible, accountable, consulted, and informed.
* **Scope**: What is in and out of scope (technologies, regions, sensitivity, users).
* **Imports**: Which external policies, Control Catalogs, and Guidance the policy references (and any exclusions, constraints, or assessment-requirement modifications).
* **Implementation plan**: When the policy becomes active (evaluation and enforcement timelines).
* **[Risks](../../model/02-definitions.html#risk)**: Which risks are mitigated vs accepted (with justification for accepted risks).
* **Adherence**: How compliance is evaluated and enforced (evaluation methods, assessment plans, enforcement methods, non-compliance handling).

This exercise produces a policy document that captures scope, imported controls and guidance, decisions for risks from a Risk Catalog, and how adherence is evaluated and enforced.

## Walkthrough

Each step explains only the fields it needs. For every field and its type, see the [Policy schema](../../schema/policy.html).

### Step 0: Metadata and mapping-references

Set `title` and `metadata`. Set `metadata.type` to `Policy` and `metadata.gemara-version` to the spec version you pass to `cue vet`, here `"1.6.0"`. Add a `metadata.mapping-references` entry for every external catalog, guidance document or policy you reference in `imports`, and for every Risk Catalog you reference in `risks`: each `reference-id` there must match one of its ids.

**Example (YAML):**

```yaml
title: "Information Security Policy for Cloud and Web Applications"
metadata:
  id: "org-policy-001"
  type: Policy
  gemara-version: "1.6.0"
  description: "Policy for cloud and web application security; references a control catalog and Risk Catalog."
  version: "1.0.0"
  author:
    id: security-team
    name: "Security Team"
    type: Human
  mapping-references:
    - id: "SEC.SLAM.CM"
      title: "Container Management Tool Security Control Catalog"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/control-catalog/control-catalog.yaml"
      description: "Control catalog for container management tool security."
    - id: "org-risk-catalog-001"
      title: "Organization Risk Catalog for Cloud and Container Workloads"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/risk-catalog/risk-catalog-example.yaml"
      description: "Risk catalog for cloud and container workload policy decisions."
```


### Step 1: Contacts

Define `contacts` with at least `responsible` and `accountable`. Each entry has `name`; optionally `affiliation` and `email`. Add `consulted` and `informed` if needed.

**Example (YAML):**

```yaml
contacts:
  responsible:
    - name: "Platform Engineering"
      affiliation: "Engineering"
      email: "platform@example.com"
  accountable:
    - name: "CISO"
      affiliation: "Security"
      email: "ciso@example.com"
  consulted:
    - name: "Legal"
      affiliation: "Legal"
  informed:
    - name: "All Engineering"
      affiliation: "Engineering"
```

### Step 2: Scope

Set `scope.in` (and optionally `scope.out`) with dimension fields that define where and to whom the policy applies:

| Field           | Purpose                    |
| --------------- | -------------------------- |
| `technologies`  | Tech stack or systems      |
| `geopolitical`  | Regions or jurisdictions   |
| `sensitivity`   | Data or asset sensitivity  |
| `users`         | User roles or populations  |
| `groups`        | Teams or org units         |

**Example (YAML):**

```yaml
scope:
  in:
    technologies:
      - "Cloud Computing"
      - "Web Applications"
    geopolitical:
      - "United States"
      - "European Union"
    users:
      - "developers"
      - "platform-engineers"
  out:
    technologies:
      - "Legacy On-Premises"
```

### Step 3: Imports

Under `imports`:

- **`policies`** — List of external policy imports. Each entry: reference-id (must match metadata.mapping-references) to reference other policy documents this policy inherits or extends.
- **`guidance`** — List of guidance imports used when the policy aligns to Layer 1 Guidance Catalogs. Each entry: reference-id (match metadata.mapping-references), optional exclusions and constraints.
- **`catalogs`** — List of catalog imports used when the policy references Layer 2 Control Catalogs. Use assessment-requirement-modifications to tailor how assessment requirements are applied (Add, Modify, Remove, Replace, or Override).
 
Ensure each `reference-id` appears in `metadata.mapping-references`.

**Example (YAML):**

```yaml
imports:
  catalogs:
    - reference-id: "SEC.SLAM.CM"
      assessment-requirement-modifications:
        - id: "CTL02-AR01-strict"
          target-id: "SEC.SLAM.CM.CTL02.AR01"
          modification-type: Override
          modification-rationale: "Require TLS and certificate pinning for all registry communication in this org."
          text: "The system MUST use TLS/SSL for all registry communication and MUST pin to the expected server certificate or public key (or certificate chain) for the registry."
        - id: "CTL02-AR02-strict"
          target-id: "SEC.SLAM.CM.CTL02.AR02"
          modification-type: Override
          modification-rationale: "Require VPN or trusted path on untrusted networks for registry traffic in this org."
          text: "On untrusted networks, the system or deployment pipeline MUST use a VPN or other trusted path for registry traffic, or MUST restrict image pulls to environments where the network is trusted."

```

### Step 4: Risk decisions

Use the [Risk Catalog Guide](../risk-catalog/) as the source for stable risk IDs. Add the catalog `metadata.id` to `metadata.mapping-references` as shown in Step 0. Each `risks.mitigated` or `risks.accepted` item has a policy-local `id` and a `risk` mapping whose `reference-id` selects that catalog and whose `entry-id` selects a risk such as `R01`.

A mitigated entry records the risk addressed by the policy. An accepted entry needs a `justification` and can include a `scope` to limit where the decision applies. For residual risk after partial mitigation, set `target-id` to the policy-local `id` of the corresponding mitigated entry.

**Example (YAML):**

```yaml
risks:
  mitigated:
    - id: "mitigate-r01-container-image-integrity"
      risk:
        reference-id: "org-risk-catalog-001"
        entry-id: "R01"
  accepted:
    - id: "accept-r01-residual-exposure"
      target-id: "mitigate-r01-container-image-integrity"
      risk:
        reference-id: "org-risk-catalog-001"
        entry-id: "R01"
      justification: >
        R01 is High severity and the infrastructure group appetite is Low.
        Mitigation remains the default. This narrow exception covers only
        emergency updates while a newly built and verified image replaces the
        affected image; the CISO must approve and review it before the next release.
      scope:
        in:
          technologies:
            - "Cloud Computing"
```

In the referenced catalog, R01 has **High** severity and belongs to a group with **Low** appetite. The appetite should guide the decision: prefer mitigation, and treat acceptance as a documented, scoped exception with an accountable review. The group `max-severity: High` is a ceiling, not a target or approval to accept every High risk.

### Step 5: Implementation plan (optional)

Add `implementation-plan` with `evaluation-timeline` and `enforcement-timeline`. Each has `start`, optional `end`, and `notes`. Optionally add `notification-process` (string).

**Example (YAML):**

```yaml
implementation-plan:
  notification-process: "Policy communicated via internal wiki and team leads; rollout via Platform Engineering."
  evaluation-timeline:
    start: "2025-03-01T00:00:00Z"
    end: "2025-06-01T00:00:00Z"
    notes: "Initial evaluation phase; automated checks rolled out by Q2."
  enforcement-timeline:
    start: "2025-06-01T00:00:00Z"
    notes: "Enforcement begins after evaluation baseline is established."
```

### Step 6: Adherence

Define `adherence` with any of the following fields. All are optional in the schema:

| Field                   | Purpose                                                                 |
| ----------------------- | ----------------------------------------------------------------------- |
| `evaluation-methods`    | List of methods: required `id`; `type` (`Intent` or `Behavioral`); `mode` (`Manual`, `Automated`); optional `required`, `description`, `executor` |
| `assessment-plans`      | Plans: required `id`, `requirement-id`, `frequency`, and `evaluation-methods`; optional `evidence-requirements`, `parameters` |
| `enforcement-methods`   | Same fields as `evaluation-methods`, but `type` is `Gate` or `Remediation` |
| `non-compliance`        | String describing handling of non-compliance                            |

**Example (YAML):**

```yaml
adherence:
  evaluation-methods:
    - id: "EV-AUTO-01"
      type: "Behavioral"
      mode: "Automated"
      required: true
      description: "CI pipeline runs control checks via Privateer."
    - id: "EV-MANUAL-01"
      type: "Behavioral"
      mode: "Manual"
      required: true
      description: "Quarterly review of exception requests."
  assessment-plans:
    - id: "plan-ctl01-ar01"
      requirement-id: "SEC.SLAM.CM.CTL01.AR01"
      frequency: "every push"
      evaluation-methods:
        - id: "EV-AUTO-02"
          type: "Behavioral"
          mode: "Automated"
          required: true
  enforcement-methods:
    - id: "EM-GATE-01"
      type: "Gate"
      mode: "Automated"
      required: true
      description: "Block merge if control check fails."
  non-compliance: "Non-compliance is reported to responsible contacts and tracked in issue tracker; critical failures block deployment."
```

The automated evaluation method runs checks with [Privateer](https://github.com/privateerproj/pvtr), a Layer 5 evaluation framework. Any tool your organization uses for automated checks works here.

### Step 7: Validation

The policy must conform to the Policy Definition defined in the CUE module. Validate with CUE:

**Validation commands:**

Using the **published** module:

```bash
go install cuelang.org/go/cmd/cue@v0.15.4
cue vet -c -d '#Policy' github.com/gemaraproj/gemara@v1.6.0 your-policy.yaml
```

If your shell can't find `cue`, add Go's install folder to your `PATH`: `export PATH="$PATH:$(go env GOPATH)/bin"`.

Fix any errors (e.g. missing required fields or type mismatches) so the policy is schema-valid.

In Gemara v1.6.0, `cue vet` checks structure and types only. It does not check that one id points to another, so a typo in any of these still passes:

- a `reference-id` in `imports` or `risks` that is not in `metadata.mapping-references`
- a `target-id` in `risks.accepted` that does not match the `id` of a `risks.mitigated` entry
- a `requirement-id` or assessment requirement `target-id` that is not in the imported catalog

Check these ids by hand before you publish the policy.

## Minimal Full Example

A complete, schema-valid copy of this policy is in [policy-example.yaml](policy-example.yaml) in this directory. The block below is a shortened version of that file. It leaves out `implementation-plan` (Step 5) and, from Step 6, the manual evaluation method, `assessment-plans` and `enforcement-methods`; its `justification` and `non-compliance` text is also shorter. Use `policy-example.yaml` when you want every section. Omit optional sections when they are not needed; keep the Risk Catalog mapping reference whenever you include a `risks` entry.

```yaml
title: "Information Security Policy for Cloud and Web Applications"
metadata:
  id: "org-policy-001"
  type: Policy
  gemara-version: "1.6.0"
  description: "Policy for cloud and web application security; references a control catalog and Risk Catalog."
  version: "1.0.0"
  author:
    id: security-team
    name: "Security Team"
    type: Human
  mapping-references:
    - id: "SEC.SLAM.CM"
      title: "Container Management Tool Security Control Catalog"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/control-catalog/control-catalog.yaml"
      description: "Control catalog for container management tool security."
    - id: "org-risk-catalog-001"
      title: "Organization Risk Catalog for Cloud and Container Workloads"
      version: "1.0.0"
      url: "https://gemara.openssf.org/how-to/risk-catalog/risk-catalog-example.yaml"
      description: "Risk catalog for cloud and container workload policy decisions."

contacts:
  responsible:
    - name: "Platform Engineering"
      affiliation: "Engineering"
      email: "platform@example.com"
  accountable:
    - name: "CISO"
      affiliation: "Security"
      email: "ciso@example.com"

scope:
  in:
    technologies:
      - "Cloud Computing"
      - "Web Applications"
    geopolitical:
      - "United States"
      - "European Union"

imports:
  catalogs:
    - reference-id: "SEC.SLAM.CM"
      assessment-requirement-modifications:
        - id: "CTL02-AR01-strict"
          target-id: "SEC.SLAM.CM.CTL02.AR01"
          modification-type: Override
          modification-rationale: "Require TLS and certificate pinning for all registry communication in this org."
          text: "The system MUST use TLS/SSL for all registry communication and MUST pin to the expected server certificate or public key (or certificate chain) for the registry."
        - id: "CTL02-AR02-strict"
          target-id: "SEC.SLAM.CM.CTL02.AR02"
          modification-type: Override
          modification-rationale: "Require VPN or trusted path on untrusted networks for registry traffic in this org."
          text: "On untrusted networks, the system or deployment pipeline MUST use a VPN or other trusted path for registry traffic, or MUST restrict image pulls to environments where the network is trusted."

risks:
  mitigated:
    - id: "mitigate-r01-container-image-integrity"
      risk:
        reference-id: "org-risk-catalog-001"
        entry-id: "R01"
  accepted:
    - id: "accept-r01-residual-exposure"
      target-id: "mitigate-r01-container-image-integrity"
      risk:
        reference-id: "org-risk-catalog-001"
        entry-id: "R01"
      justification: "High-severity R01 exceeds the infrastructure group low appetite; this temporary residual-risk exception requires CISO approval and review before the next release."
      scope:
        in:
          technologies:
            - "Cloud Computing"
adherence:
  evaluation-methods:
    - id: "EV-AUTO-01"
      type: "Behavioral"
      mode: "Automated"
      required: true
      description: "CI pipeline runs control checks."
  non-compliance: "Non-compliance is reported to responsible contacts and tracked."
```

## What's Next

- Use the policy in **[Layer 5](../../model/07.2-Layer-5.html)** evaluations to determine whether implementations conform.
- Use **[Layer 7](../../model/07.4-Layer-7.html)** audit and continuous monitoring to assess policy effectiveness.

See the [Policy schema documentation](https://gemara.openssf.org/schema/policy.html) and [policy.cue](https://github.com/gemaraproj/gemara/blob/main/policy.cue) for the full specification.
