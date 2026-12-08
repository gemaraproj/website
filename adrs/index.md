---
layout: page
description: "Architecture decision records for Gemara: the context, decision and consequences behind past structural choices. New decisions are recorded in enhancement proposals."
---

# Architecture Decision Records

Gemara no longer writes new Architecture Decision Records (ADRs). The records below stay as the
history of past decisions, and they keep their current statuses.

New decisions are recorded in enhancement proposals in the
[enhancements repository](https://github.com/gemaraproj/enhancements). Anyone can write a
proposal. When maintainers choose between options, they record the choice and the reason in the
proposal's **Decision** section. The proposal and its decision stay in one document.

To change or reverse a decision recorded here, open an enhancement proposal and link the ADR it
affects.

## Records

{% assign adrs = site.pages | where_exp: "p", "p.path contains 'adrs/'" | where_exp: "p", "p.name != 'index.md'" | sort: "path" %}
{% for adr in adrs %}- **ADR-{{ adr.name | slice: 0, 4 }}** — [{{ adr.title }}]({{ adr.url | relative_url }})
{% endfor %}

## Format

The records follow the format described at [adr.github.io](https://adr.github.io/):

1. **Status** - Proposed, Accepted, Rejected, Deprecated, or Superseded
2. **Context** - The situation and problem that led to the decision
3. **Decision** - The architectural decision and its rationale
4. **Consequences** - Positive, negative, and neutral outcomes
5. **Alternatives Considered** - Other options that were evaluated
