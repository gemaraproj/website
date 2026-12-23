---
layout: page
title: Shared Schema Concepts
description: "How metadata, mapping-references, imports, groups, applicability-groups, and policy scope fit together across Gemara artifacts."
---

Gemara organizes compliance activities into Definition layers (Layers 1-3, which produce document **Catalogs** and **Policies**) and Measurement layers (Layers 5-7, which produce timestamped **Logs**). See [The Gemara Model](../../model/) and [Definitions](../../model/02-definitions.html) for the full vocabulary.

Across the Definition schemas, a small set of shared structures ties documents together:

- `metadata` identifies the artifact and declares external references and applicability vocabularies.
- `mapping-references` registers external documents under local IDs so entries can cite them.
- `imports` pulls entries from external documents into a Catalog or adopts requirements into a Policy.
- `groups` organizes entries within a single document.
- `applicability-groups` tags entries with the contexts where they apply so Policies can select them.
- `scope` defines who or what a Policy (or an accepted Risk) governs.

## Quick Comparison

Three concepts share the word "group" and two handle external documents. They serve different roles:

| Field | Where it lives | Scope | Purpose |
|:------|:---------------|:------|:--------|
| `groups` | Top level of a Catalog | Document-local | Structural organization (e.g., control families or risk categories). Each entry belongs to one `group`. |
| `metadata.applicability-groups` | Artifact `metadata` | Declared in the Catalog; selected by Policies | Context tags (e.g., maturity levels, TLP levels, product domains). Each entry can list multiple `applicability` IDs. |
| `scope.in.groups` / `scope.out.groups` | `Policy` (and `AcceptedRisk`) | Policy governance boundary | Free-form identifiers describing organizational or user groups governed by the Policy. |
| `metadata.mapping-references` | Artifact `metadata` | Document-local ID registry | Assigns a local `id` (plus title, version, optional URL) to an external document. Does **not** import its entries. |
| `imports` | Catalog (`#Catalog`) or `Policy` (`#Imports`) | Cross-artifact reuse | Pulls entries from referenced Catalogs (in a Catalog) or selects requirements, exclusions, constraints, and `applicability` (in a Policy). |

---

## Metadata

Every Gemara artifact carries a `metadata` header defined by [`#Metadata` in `metadata.cue`](https://github.com/gemaraproj/gemara/blob/main/metadata.cue). It provides unambiguous parsing and provenance across layers:

- **Identity and lifecycle:** `id`, `type` (`#ArtifactType`), `gemara-version`, `description`, `author`, plus optional `version`, `date`, and `draft`.
- **Shared registries:** optional `mapping-references` and `applicability-groups` (IDs within each list must be unique).
- **Controlled vocabulary:** optional `lexicon`, typed as `#ArtifactMapping` (a `reference-id` pointing to an entry in `metadata.mapping-references`, rather than a bare URL).

---

## Mapping References

`metadata.mapping-references` is a back-matter registry of external documents or authorities that the current artifact cites, defined by [`#MappingReference` in `mapping_inline.cue`](https://github.com/gemaraproj/gemara/blob/main/mapping_inline.cue). Each entry records a local `id`, `title`, `version`, and optional `description` and `url` (any URI scheme is accepted, such as `https`, `oci`, `file`, `s3`, or `arn`).

Declaring an entry in `mapping-references` **only registers a local identifier** so other fields in the same document can point to it via `reference-id` (`#ArtifactMapping`, `#EntryMapping`, or `#MultiEntryMapping`). It does **not** automatically make the external document's entries part of the current document.

```yaml
metadata:
  id: org-policy-001
  type: Policy
  gemara-version: "1.6.0"
  description: "Example policy referencing an external control catalog."
  author:
    id: security-team
    name: "Security Team"
    type: Human
  mapping-references:
    - id: OSPS-B
      title: "Open Source Project Security Baseline"
      version: "2025-10-10"
      url: "https://baseline.openssf.org"
```

---

## Imports: Catalogs vs. Policies

Both Catalogs and Policies have an `imports` field, but they have different shapes and roles (see [gemaraproj/gemara#653](https://github.com/gemaraproj/gemara/issues/653) and [ADR-0017](https://github.com/gemaraproj/enhancements/blob/main/decisions/0017-base-catalog-type.md)).

### Catalog `imports`

Catalogs share a base `#Catalog` type whose optional `imports` field is a list of `#MultiEntryMapping` objects (`reference-id` matching `metadata.mapping-references`, plus `entries` listing specific external entry IDs). This supports composable catalogs -- for example, a technology-specific catalog pulling shared definitions from a core catalog. Catalog `imports` references entries by ID and does not filter by `applicability`.

```yaml
imports:
  - reference-id: CCC.Core
    remarks: "Adopt core controls into this service catalog."
    entries:
      - reference-id: CCC.Core.C01
```

### Policy `imports`

In [`policy.cue`](https://github.com/gemaraproj/gemara/blob/main/policy.cue), `imports` (`#Imports`) is a structured object that separates external documents by kind:

- **`policies`** (`#ArtifactMapping`): references parent Policy documents for policy inheritance.
- **`catalogs`** (`#CatalogImport`): adopts a Control Catalog by `reference-id`, with optional `exclusions` (control or assessment requirement IDs to leave out), `constraints` (ad hoc prescriptive requirements tied to a `target-id`), and `applicability` (which applicability groups to adopt).
- **`guidance`** (`#GuidanceImport`): adopts a Guidance Catalog by `reference-id`, with optional `exclusions` and `constraints`. (Adding `applicability` selection to `#GuidanceImport` is tracked in [gemaraproj/gemara#644](https://github.com/gemaraproj/gemara/pull/644).)

---

## Groups

Catalog `groups` are document-local organizational groupings (such as control families in a Control Catalog or risk categories in a Risk Catalog). Per [ADR-0020](https://github.com/gemaraproj/enhancements/blob/main/decisions/0020-groups.md), Gemara uses `groups` / `group` consistently instead of older artifact-specific names like `families` or `categories`.

- Each group uses [`#Group` in `metadata.cue`](https://github.com/gemaraproj/gemara/blob/main/metadata.cue) (`id`, `title`, `description`).
- Each catalog entry assigns a single `group` ID (not a list).
- When a catalog defines entries (such as `controls` in `#ControlCatalog` or `guidelines` in `#GuidanceCatalog`), `groups` is required and CUE validates that every entry's `group` matches a declared group `id`.

Groups exist to structure and browse a single catalog. They are not used to filter entries across documents.

---

## Applicability Groups

`metadata.applicability-groups` declares the context tags meaningful inside an artifact, also using `#Group` (`id`, `title`, `description`). Unlike `groups`:

- Gemara does not prescribe a fixed vocabulary -- catalog authors define IDs that fit their domain (for example, maturity levels in the OSPS Baseline or TLP data classifications in FINOS CCC).
- An element can carry **multiple** IDs in its `applicability` list (e.g., `applicability: [maturity-2, maturity-3]`).
- Where `applicability` lives depends on the catalog type:
  - In [`#ControlCatalog`](https://github.com/gemaraproj/gemara/blob/main/controlcatalog.cue), `applicability` is required on each `#AssessmentRequirement`, and `metadata.applicability-groups` is required whenever `controls` are listed.
  - In [`#GuidanceCatalog`](https://github.com/gemaraproj/gemara/blob/main/guidancecatalog.cue), `applicability` is optional on each `#Guideline` and validated against `metadata.applicability-groups` when present.
- In a [`#Policy`](https://github.com/gemaraproj/gemara/blob/main/policy.cue), `imports.catalogs[].applicability` selects which applicability groups to adopt from an imported catalog. A requirement is in play when **any** of its applicability IDs is selected.

```yaml
# Inside a ControlCatalog
metadata:
  applicability-groups:
    - id: maturity-1
      title: "Maturity Level 1"
      description: "Baseline requirements for all projects."
    - id: maturity-2
      title: "Maturity Level 2"
      description: "Requirements for mature projects."

groups:
  - id: AC
    title: "Access Control"
    description: "Controls governing identity and access."

controls:
  - id: OSPS-AC-01
    title: "Use MFA for Sensitive Actions"
    objective: "Require multi-factor authentication for privileged operations."
    group: AC
    assessment-requirements:
      - id: OSPS-AC-01.01
        text: "Project maintainers MUST use MFA."
        applicability: [maturity-1, maturity-2]
```

```yaml
# Inside a Policy importing that catalog
imports:
  catalogs:
    - reference-id: OSPS-B
      applicability: [maturity-1]
```

Note on current validation: CUE validates `applicability` values against `metadata.applicability-groups` **within the same catalog**, but does not currently cross-check `imports.catalogs[].applicability` in a Policy against the external catalog file (see [gemaraproj/gemara#653](https://github.com/gemaraproj/gemara/issues/653)).

---

## Policy Scope

In the Gemara model, a **Policy** is a clearly-scoped set of rules based on an organization's **Risk Appetite**. In [`policy.cue`](https://github.com/gemaraproj/gemara/blob/main/policy.cue), `#Scope` defines **who or what the Policy governs** (and optionally where an `#AcceptedRisk` applies) through required `in` and optional `out` `#Dimensions`:

- `technologies`: technology categories or services
- `geopolitical`: geopolitical regions
- `sensitivity`: data classification levels
- `users`: user roles
- `groups`: organizational or user groups

```yaml
scope:
  in:
    technologies: [cloud-containers]
    groups: [platform-engineering]
  out:
    technologies: [legacy-mainframe]
```

Keep `scope` and `applicability` distinct: `scope` states **who or what the Policy governs**, while `imports.catalogs[].applicability` selects **which catalog requirements apply to them**. Dimension fields in `#Scope` are currently free-form strings and are not validated against a catalog's `applicability-groups` (any future coupling between scope and applicability is tracked in [gemaraproj/gemara#706](https://github.com/gemaraproj/gemara/issues/706)).

---

## Further Reading

- [Schemas](../../schema/) and the [CUE Central Registry](https://registry.cue.works/docs/github.com/gemaraproj/gemara@v1) for full field definitions
- [Write a control catalog](../../how-to/control-catalog/), [Turn best practices into guidance](../../how-to/guidance-catalog/), [Build a risk catalog](../../how-to/risk-catalog/), and [Write an organizational policy](../../how-to/policy/) for complete end-to-end examples
