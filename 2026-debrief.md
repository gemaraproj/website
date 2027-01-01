---
layout: page
title: "Gemara: 2026 in review"
description: "What changed in Gemara in 2026: version 1.0, new schemas, libraries and tools, who is using it, and what is proposed for 2027."
---

In 2026, Gemara reached version 1.0, giving tools and other projects a stable foundation to build on.

[Gemara](https://gemara.openssf.org) is an OpenSSF project that gives security and compliance work a shared structure. It has two parts: a model that sorts the work into seven layers, from high-level guidance to audits, and a set of schemas that let software read and exchange the information at each layer.

## The year’s milestones

* **March:** We published the [Gemara whitepaper](https://openssf.org/blog/2026/03/09/introducing-the-gemara-model/), which explains the model and why it’s needed. It came with an episode of the [What’s in the SOSS? podcast](https://openssf.org/podcast/2026/03/10/whats-in-the-soss-podcast-55-s3e7-the-gemara-project-grc-engineering-model-for-automated-risk-assessment/).
* **April:** [Version 1.0](https://openssf.org/newsletter/2026/04/21/openssf-newsletter-april-2026/) arrived, with stable schemas for controls and for evaluation results.
* **May to September:** Six feature releases followed, up to version 1.6.
* **December:** [Advent of Gemara](https://revanite.io/guides/advent-of-gemara) marked the holidays with 24 days of short workshops and puzzles.

## The whole picture

At the start of the year, Gemara had schemas for guidance, threats, controls, policy and evaluations. Now it also covers attack methods, risk catalogs, enforcement and audits. There’s a format for mapping one framework to another as well.

That means one connected trail can run from a principle all the way to an audit result, with each step pointing back to the one before.

This year we stabilized the schemas for Layer 2 (threats and controls) and Layer 5 (evaluations). The rest are still experimental while people try them out and tell us what needs to change. We’re getting a lot more of that feedback now, and it’s making the schemas better.

The stable schemas get extra protection. Since April, an automatic check has flagged changes that would stop existing files from working.

## Tools to build with

A format is only as useful as the tools around it. This year the project added or expanded:

* **Libraries** for [Go](https://github.com/gemaraproj/go-gemara), [Python](https://github.com/gemaraproj/gemara-python) and [React](https://github.com/gemaraproj/gemara-react)
* [**grcli**](https://github.com/gemaraproj/grcli), a command-line tool for checking and publishing Gemara files
* **A [GitHub Action](https://github.com/gemaraproj/gemara-publish-action)** for publishing from your own pipeline
* **An [MCP server](https://github.com/gemaraproj/gemara-mcp)** that helps AI assistants write valid Gemara files

Results can also be converted to OSCAL and SARIF, so Gemara works with tools you may already use.

## Who’s using it

The [Open Source Project Security (OSPS) Baseline](https://baseline.openssf.org), Common Cloud Controls, Privateer and [ComplyTime](https://github.com/complytime) all build on Gemara. This year they were joined by CNCF’s refreshed [Cloud Native Security Controls Catalog](https://contribute.cncf.io/blog/2026/06/10/cloud-native-security-controls-catalog).

More than 50 people contributed across the project’s repositories this year.

## Part of something bigger

Gemara is at the heart of an ecosystem of projects that are maintained together.

**Gemara** provides the shared format for requirements and results. **Common Cloud Controls** uses it to describe what secure cloud services look like, and the **OSPS Baseline** uses it to do the same for open source projects. **Privateer** tests whether real systems measure up, and the ORBIT Working Group’s [OSPS Baseline scanner](https://github.com/ossf/pvtr-github-repo-scanner), built as a Privateer plugin, does that for GitHub repositories. You can read more in our [year in review for Privateer](https://privateerproj.com/2026-debrief/).

These projects share maintainers as well as a format, so what we learn in one quickly reaches the others.

## What’s next

The community is discussing priorities for 2027 now. The [draft roadmap](https://github.com/gemaraproj/website/pull/63) proposes stabilizing more of the schemas, growing `grcli`, and writing down what good Gemara looks like, not only what’s valid. Bigger changes now start as proposals in our new [enhancements repository](https://github.com/gemaraproj/enhancements), where anyone can comment or write one.

If you’re new, come and find us in \#gemara on the OpenSSF Slack, or [on GitHub](https://github.com/gemaraproj).

Thank you to everyone who wrote, reviewed, tested and questioned this work.
