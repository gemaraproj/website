---
layout: page
title: Ecosystem
nav-title: Ecosystem
---

Gemara is a small ecosystem of repositories, each with a deliberate scope. This page records what each one holds today, so contributors know where a change should go and reviews stay focused. Changes to these scopes start as [enhancement proposals](https://github.com/gemaraproj/enhancements).

| Repository | Scope |
| --- | --- |
| **[gemara](https://github.com/gemaraproj/gemara)** (spec) | Declarative definitions: the model and the CUE schemas, in one module (`github.com/gemaraproj/gemara@v1`). Deliberately slow-moving; changes are controlled and reviewed carefully. A bundle contract for OCI registries is in review in [gemaraproj/gemara#648](https://github.com/gemaraproj/gemara/pull/648). |
| **SDKs** ([Go](https://github.com/gemaraproj/go-gemara), [Python](https://github.com/gemaraproj/gemara-python), [React](https://github.com/gemaraproj/gemara-react)) | Deliberately kept small. The Go SDK also packs artifact bundles. |
| **[grc-store-clientkit](https://github.com/gemaraproj/grc-store-clientkit)** | Shared Go library for publishing to and consuming from registries: bundle management and trust and signing wiring, used by tools that talk to a hub. It builds on the bundle packing in `go-gemara`. Its wire shapes come from `grc-store-protocol`, which is maintained outside gemaraproj. |
| **[grcli](https://github.com/gemaraproj/grcli)** | The workbench CLI. Executes and interprets what the spec declares. |
| **[gemara-publish-action](https://github.com/gemaraproj/gemara-publish-action)** | GitHub Action for publishing Gemara artifact bundles to OCI registries. It embeds its own CLI; [gemaraproj/gemara-publish-action#40](https://github.com/gemaraproj/gemara-publish-action/pull/40) would move it onto grcli. |
| **[gemara-ai](https://github.com/gemaraproj/gemara-ai)** | AI skills, OpenPackage bundles, and MCP configurations for agents working with Gemara artifacts. Its plugin runs gemara-mcp. |
| **[gemara-mcp](https://github.com/gemaraproj/gemara-mcp)** | The Gemara MCP server. Whether it should merge into grcli is an open question in [gemaraproj/grcli#17](https://github.com/gemaraproj/grcli/issues/17). |
| **[gemara-mcp-eval-infra](https://github.com/gemaraproj/gemara-mcp-eval-infra)** | Output-determinism evaluation harness for gemara-mcp. |
| **[enhancements](https://github.com/gemaraproj/enhancements)** | Enhancement proposals and Architecture Decision Records. |
| **[website](https://github.com/gemaraproj/website)** | Source for this site: documentation, tutorials, and specifications. |
| **[community](https://github.com/gemaraproj/community)** | Community content proposals. |
| **[.github](https://github.com/gemaraproj/.github)** | Organization governance: charter, maintainers, contributor ladder, code of conduct, and security policy. |
| **[awesome-gemara](https://github.com/gemaraproj/awesome-gemara)** | A curated list of resources, tools, and projects related to Gemara. |

Two boundaries worth calling out:

- If it's a shape or a format that clients and the hub must agree on, it goes in the spec — not in an SDK, where it would become "one SDK's opinion" ([ADR-0023](https://github.com/gemaraproj/enhancements/blob/main/decisions/0023-declarative-contracts-in-spec-repo.md)).
- If it's shared behavior for publishing or consumption, it goes in grc-store-clientkit, not the SDKs ([ADR-0024](https://github.com/gemaraproj/enhancements/blob/main/decisions/0024-publishing-consumption-in-client-kit.md)).
