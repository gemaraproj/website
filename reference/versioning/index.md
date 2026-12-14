---
layout: page
title: Versioning and lifecycle
description: "How the Gemara specification and SDKs are versioned, and how schemas move from experimental to stable to deprecated."
---

Project release deliverables are divided into the **Core Specification** and language-specific **SDKs**.

* **Core Specification Release:** The CUE schemas are versioned and released as the core specification. These schemas implement the Model, which is published separately.
* **SDK Releases:** Language-specific implementations that provide tooling, types, and helpers to work with Gemara documents. SDK types are generated from the CUE schemas.

Each **maintains its own** independent [SemVer](https://semver.org/) lifecycle.

## Specification Release Versioning

The core specification release versions the CUE schemas as a single unit.

| Change Type | Version Bump | Examples                                                     |
|:------------|:-------------|:-------------------------------------------------------------|
| Major       | v2.0.0       | Breaking changes to Stable schemas.                         |
| Minor       | v1.(x+1).0   | Additive changes, schema promotions, new optional fields, or new enum values. |
| Patch       | v1.x.(y+1)   | Bug fixes in schema logic or documentation.                  |

## Schema Lifecycle and Major Version Example

Possible schema states include: **Experimental** → **Stable** → **Deprecated**. Each schema file declares its state with a `@gemara(status="...")` attribute, for example `@gemara(status="stable")`.

The following table illustrates how schemas progress through their lifecycle and how major version changes are handled:

| Version | Status              | Change Type | Example Scenario                        |
|:--------|:--------------------|:------------|:----------------------------------------|
| v1.0.0  | Experimental        | Initial     | Schema first published                  |
| v1.1.0  | Experimental        | Minor       | Optional fields added                   |
| v1.2.0  | Stable              | Minor       | Promoted to Stable                      |
| v1.3.0  | Stable              | Minor       | Additive changes                        |
| v1.3.1  | Stable              | Patch       | Bug fix                                 |
| v1.4.0  | Stable              | Minor       | Field deprecated, replacement added     |
| v1.5.0  | Stable → Deprecated | Minor       | Original deprecated, replacement Stable |
| v2.0.0  | Stable              | Major       | Deprecated schema removed               |
| v2.1.0  | Stable              | Minor       | Additive changes                        |

## Experimental Status
* All new schemas start as Experimental.
* Adding Experimental schemas or making breaking changes triggers minor version increments.
* Breaking changes and performance issues may occur during this phase.
* These schemas may not be feature-complete.

## Stable Status

* Schemas promote independently and at different times (e.g., ControlCatalog can be Stable while Policy remains Experimental).
* When a schema is promoted to Stable, all types it references must also be Stable (e.g., promoting `#ControlCatalog` requires `#Catalog`, `#Metadata`, `#Group`, and any other referenced types to already be Stable).
* Stable schemas may only reference other Stable types.
* Stable schemas maintain backward and forward compatibility within major versions, allowing **additive optional changes** only.
* Breaking changes require major version increments and should be avoided in all normal circumstances.

### Readers and validators

* Adding a value to an enum is an additive change and ships in a minor release.
* Readers must tolerate what a newer minor version adds: ignore unknown optional fields, and accept enum values they don't recognize, keeping the original value rather than failing the document.
* Readers must not treat an unrecognized value as a favorable outcome. For example, an unrecognized evaluation result must not roll up to `Passed`.
* Validate a document against the schema for the version in its `gemara-version`, not whatever schema the tool happens to have. Schema definitions are closed, so an older schema will reject fields and values a newer minor version added, and no reader tolerance changes that.

### When validation can be tightened

Within a major version, tightening validation on a Stable schema is allowed when it doesn't change the documented contract:

* It fixes a bug, meaning the schema accepted values the documented contract never allowed.
* It enforces a rule the documentation already states. If a doc comment says a value "must be" something and the schema doesn't check it, the check can be added later, because the expectation was already set. This ships as a patch.

Allowed tightening still needs a narrowly scoped, reviewed `.oasdiff-allow` entry in the gemara repository, since `make breaking-check` reports it as a breaking change.

Tightening that adds a new rule the documentation never stated is a breaking change and needs a major version.

## Deprecated Status

* Schemas or fields within schemas may be deprecated when replaced.
* Replacement schema or field must be added in Experimental status and promoted to Stable before deprecation.
* Deprecated schemas and fields maintain the same support guarantees as Stable schemas and remain functional.
* Deprecated schemas are removed in the next major version release.

## SDK Release Versioning

SDK releases are versioned independently to allow for rapid iteration on tooling, bug fixes, and utilities without requiring core specification version bumps.

* The CUE schemas in the core specification release are the source of truth for validation.
* SDKs must explicitly document which core specification release version they support.
* When a new core specification release is published, SDKs regenerate their types from the updated schemas and release new versions that support the updated specification.

The spec version each SDK supports is listed on the [SDKs page](../../sdk/#supported-specification-versions).
