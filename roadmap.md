---
layout: page
title: Roadmap
description: "Gemara's proposed strategic priorities for 2027, planned tool specifications and completed milestones."
redirect_from:
  - /specifications/
---

This document outlines the strategic priorities ("big rocks") for Gemara in 2027 and beyond. This roadmap is a living document and is subject to change based on community feedback and evolving industry requirements.
These are high-level strategic initiatives, not actionable tasks. They represent major directions and aspirations for the project.

These priorities are proposed for discussion at the 2027 roadmapping session. They build on the direction agreed at the Gemara Roadmapping 2026 Workshop.
We welcome input and participation in future roadmapping discussions. Join our [biweekly meetings](https://github.com/gemaraproj/gemara/blob/main/README.md#contributing) to help shape the project's direction.

**Live tracking:** Day-to-day progress against these priorities, including the issues, PRs, and discussions driving each one, is tracked on the [Gemara Roadmap project board](https://github.com/orgs/gemaraproj/projects/1). Browse it to see what's in flight, what's queued up, and where new contributors can plug in.

## 2027 Goal

Stabilize the schemas that are still experimental, starting with the guidance and policy layers (Layers 1 and 3), and make Gemara practical to write, check and exchange.

### Strategic Priorities

The largest changes are written up as proposals in the [enhancements repository](https://github.com/gemaraproj/enhancements). The ones linked here are still open, so their designs may change.

* **Stabilize Schemas**: Promote GuidanceCatalog ([#611](https://github.com/gemaraproj/gemara/issues/611)), Policy ([#529](https://github.com/gemaraproj/gemara/issues/529)) and MappingDocument ([#610](https://github.com/gemaraproj/gemara/issues/610)) to stable, and resolve the known issues blocking RiskCatalog, EnforcementLog and AuditLog. Three pieces of design work come first:
  * **Cross-artifact integrity** ([proposal 0009](https://github.com/gemaraproj/enhancements/pull/10)): define what a reference from one artifact to another must resolve to, so that tools can catch broken ones.
  * **Applicability and selection** ([proposal 0008](https://github.com/gemaraproj/enhancements/pull/12)): define how a Policy states what it covers and selects the requirements that apply.
  * **Risk assessment** ([proposal 0003](https://github.com/gemaraproj/enhancements/pull/15)): connect risks to the assets they affect, the controls that treat them and the risk that remains.

  *Why: Adopters and SDKs can only promise stability as far as the schemas do, and these changes are much harder to make once a schema is stable.*

* **Simplify Tooling Around grcli** ([proposal 0004](https://github.com/gemaraproj/enhancements/pull/14)): Focus [`grcli`](https://github.com/gemaraproj/grcli) on building, publishing and auditing Gemara artifacts with any OCI registry, and fold the [MCP server](https://github.com/gemaraproj/gemara-mcp) into it. Keep authoring guidance in Gemara's [AI skills](https://github.com/gemaraproj/gemara-ai). *Why: Several tools do the same work today and can disagree about the same artifact. Fewer tools give authors one answer and are easier to maintain.*

* **Dogfood Gemara**: Use Gemara artifacts and tooling to run the project's own governance, and write down the conventions that work as idiomatic Gemara. Check those conventions against what adopters do, publish the artifacts as reference examples, and build the conventions into the AI skills. *Why: Schemas say what is valid, not what is good. Using our own model shows us the difference, and finds gaps before adopters do.*

* **Mature SDKs**: Publish the tool specifications planned below, and bring the Go, Python and React SDKs into line with them. *Why: A written contract keeps SDKs in different languages consistent and lets third-party tools interoperate.*

## Planned Specifications

Tool specifications will define how tools and SDKs that implement Gemara must ingest, resolve and exchange artifacts, so that independent implementations reach the same results from the same inputs. None has been published yet. The first one planned is:

* **Requirements Resolution**: how a Gemara Policy resolves its imported Guidance and Control Catalogs, applies the Policy's constraints and exclusions, and produces the set of effective requirements.

## Completed Milestones

### 2026

See [Gemara: 2026 in review](./2026-debrief).

### 2025

* Establishment of the layered data approach (Layers 1-4)
* Adoption by OpenSSF OSPS Baseline and FINOS CCC

## Contributing

If you have suggestions for the roadmap:

* Open an [Issue](https://github.com/gemaraproj/gemara/issues/new/choose) to start a discussion
* Join our biweekly meetings to discuss roadmap changes (see the Community [page](./community) for details)

Changes to strategic priorities require community consensus through discussion in meetings or issues, not direct edits to this document.
