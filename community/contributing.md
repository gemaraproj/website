---
layout: page
title: Contributing
description: "How to contribute to Gemara: issues and triage, proposals, decisions, schema compatibility, signing off commits (DCO), and working with AI tools."
nav-title: Contributing
---

Thanks for your interest in contributing to Gemara! Contributions of all
kinds are welcome including docs, schemas, SDKs, examples, and ideas. This page
covers a few things worth knowing before you open a pull request, including
how we like AI-assisted work to be attributed.

## Getting started

- Sign off your commits with `git commit -s` (see [DCO](#dco) below).
- Use [Conventional Commits](https://www.conventionalcommits.org/) for PR
  titles, for example `docs: fix typo on the model page`.
- Run `make cleanup` before committing to clear out generated files.

Planning something larger? Read [Issue or proposal?](#issue-or-proposal) and come say hello first. We're happy to help shape
the idea:

- **Slack:** [#gemara](https://openssf.slack.com/archives/C09A9PP765Q) on OpenSSF Slack
- **Meetings:** every other Thursday — see the [OpenSSF calendar](https://calendar.google.com/calendar/u/0?cid=czYzdm9lZmhwNWk5cGZsdGI1cTY3bmdwZXNAZ3JvdXAuY2FsZW5kYXIuZ29vZ2xlLmNvbQ)

## Issue or proposal?

Every change takes one of two routes. Pick the route before you write
anything.

**Open an issue** in the affected repository for:

- a bug
- a documentation fix or improvement
- a small, backward-compatible addition, such as a new optional field
- anything you aren't sure about

Then follow [the issue route](#the-issue-route) below.

**Write an enhancement proposal** in the
[enhancements repository](https://github.com/gemaraproj/enhancements) when a
change:

- adds, removes, or renames an artifact type, or reshapes an existing one
- breaks the schema contract (see [Schema compatibility](#schema-compatibility))
- changes the logical model or how layers relate to each other
- spans more than one repository, such as the schemas, the SDKs, and this site
- needs discussion before anyone can agree on a design

Then follow [Writing a proposal](#writing-a-proposal) below.

Don't open a pull request that adds or changes schema design, semantics, or
normative rules (MUST, SHOULD) until a maintainer has agreed to the design on
the issue or in an accepted proposal.

Not sure which route? Open an issue and ask. A maintainer will tell you if it
needs a proposal.

The **Feature request** issue template and the `enhancement` label are for
issues. They are not enhancement proposals.

## The issue route

Follow these steps in order. Don't skip ahead.

1. **Search before you open anything.** Look through the repository's open
   and closed issues and its open pull requests. In gemaraproj/gemara, that's
   the [issues](https://github.com/gemaraproj/gemara/issues?q=is%3Aissue) and
   [pull requests](https://github.com/gemaraproj/gemara/pulls). If an issue
   already covers your problem, comment there with your use case instead of
   opening a new one. If a pull request already exists for it, review or
   comment on that pull request instead of opening another.
2. **Open one issue per problem,** using the issue template. Say who runs into
   the problem and what fixing it would make possible.
3. **Wait for triage.** New issues arrive labeled `maintainer-triage`, which
   means no maintainer has looked yet. Wait for a maintainer to remove the
   label. That means the scope is agreed and the work is worth doing. This
   applies to issues you open yourself too. Triage decides whether a change is
   worth making, not only whether the problem is real.
4. **Say you're taking it.** Comment on the issue that you'd like to work on
   it. If someone else is assigned, or a pull request is already linked to
   the issue, pick a different issue.
5. **Wait to be assigned, if a maintainer asks.** When volume is high,
   maintainers may ask you to wait to be assigned before you start. If they
   do, don't start until the issue is assigned to you. If more than one
   person asks, the person who reported the issue gets first pick; otherwise
   it goes to the first person who asked after triage.
6. **Open one pull request for the issue,** and link it in the description,
   for example `Fixes #123`.
7. **If you stop,** say so on the issue so a maintainer can assign someone
   else.

Before you open a pull request, check the issue. All of these must be true:

- it doesn't have the `maintainer-triage` label
- no one else is assigned to it
- no open pull request is linked to it
- if a maintainer asked you to wait to be assigned, you're assigned
- if the change adds or changes schema design, semantics, or normative rules,
  a maintainer has agreed to the design on the issue

What happens if you skip a step:

- A pull request with no linked issue gets the `needs-issue` label and may be
  closed.
- A pull request whose issue still carries `maintainer-triage` is moved to
  draft automatically and isn't reviewed until the issue is triaged.
- A pull request for an issue that's assigned to someone else, or that you
  were asked to wait on, isn't reviewed, and may be closed.
- A second pull request for an issue that already has one may be closed as a
  duplicate.

Typo fixes, small documentation corrections, and test-only changes don't need
an issue. You can open a pull request for those directly.

Opening the issue first gives everyone a chance to shape the idea before time
is spent on it, and to catch scope or design questions early, when they're
cheap to fix and review.

## Pull request limits

A small team reviews every pull request personally. While submission volume
is high, GitHub moderation limits apply to users without write access: at
most five open pull requests per user, with additional restrictions on
recently created accounts. Once you have five open, you can open another when
one is merged or closed. The limits keep each review thorough rather than
rushed. Focusing on a handful of pull requests at a time also tends to
produce reviews that are easier to act on, for contributor and reviewer
alike. We lift the limits when volume returns to a level the team can keep
pace with.

If you're adding test coverage, bundle related tests into one pull request;
it counts once toward the limit.

## Writing a proposal

Anyone can write a proposal.

1. **Search first.** Look through the
   [enhancements issues and pull requests](https://github.com/gemaraproj/enhancements/issues?q=)
   for an existing proposal on the same topic.
2. **Open a tracking issue** in the enhancements repository with the
   *Enhancement* template. Its number becomes the proposal number.
3. **Write the proposal** and open a pull request. The
   [enhancements README](https://github.com/gemaraproj/enhancements#process)
   walks through each stage.

A proposal can be revised at any time until the change ships.

## Architecture Decision Records

When maintainers choose between two or more viable options, they record the
choice as an Architecture Decision Record (ADR) in the enhancements
repository's [`decisions/`](https://github.com/gemaraproj/enhancements/tree/main/decisions)
folder.

- **Who writes them:** maintainers. If you think a decision needs an ADR, say
  so on the proposal or the issue.
- **When:** only when there was a choice between options. There's no ADR when
  only one option was viable, or when a change is large or breaking but
  involved no choice.
- **Status:** an ADR merges as `Accepted` or `Rejected`.
- **After it merges, an ADR doesn't change.** No wording, typo, link, or
  formatting fixes, no renaming, no deleting.
- **The one allowed edit** is a note at the end of the Status line when a
  later ADR replaces or changes the decision:

  ```markdown
  - **Status:** Accepted; Superseded by [ADR-0042](./0042-new-thing.md)
  - **Status:** Accepted; Modified by [ADR-0042](./0042-new-thing.md)
  ```

- **To change a decision,** write a new ADR, and add the note to the old one
  in the same pull request.

Maintainers turn away any other edit to a merged ADR in review.

## Schema compatibility

The schemas are a public contract. The [versioning page](../reference/versioning/)
covers releases and the schema lifecycle. For changes to Stable schemas:

- **Adding an enum value** is an additive change and ships in a minor release.
- **Readers** (SDKs and tools) must tolerate what a newer minor version adds:
  ignore unknown optional fields, and accept enum values they don't recognize,
  keeping the original value instead of failing the document.
- **Readers must not treat an unrecognized value as a good outcome.** For
  example, an unrecognized evaluation result never rolls up to `Passed`.
- **Validate a document against the schema for its `gemara-version`,** not
  whichever schema a tool happens to have. An older schema rejects fields and
  values that a newer minor version added.
- **Tightening validation** within a major version is allowed only when it
  fixes a bug (the schema accepted values the documented contract never
  allowed) or enforces a rule the documentation already states. It ships as a
  patch and still needs a reviewed `.oasdiff-allow` entry. Tightening that adds
  a rule the documentation never stated is a breaking change.
- **Breaking changes** need a major version, or a narrowly scoped, justified
  `.oasdiff-allow` entry in a reviewed pull request. Run `make breaking-check`
  in the [gemara repository](https://github.com/gemaraproj/gemara/blob/main/CONTRIBUTING.md#schema-compatibility)
  before you open a schema pull request.

For any schema, Stable or not, removing a field or type needs evidence that
it has no real use case, or that it adds complexity for little benefit.
Finding it unset in public documents isn't evidence of either, because many
adopters use Gemara without publishing their documents.

## DCO

Gemara uses the [Developer Certificate of Origin](https://developercertificate.org/),
so please sign off your commits with `git commit -s`. The sign-off says that
you wrote the change, or otherwise have the right to submit it. So it should
be yours, even when an AI tool helped you write it.

## Working with AI

AI-assisted contributions are welcome. We just ask that you be open about
where AI was involved, so reviewers and future maintainers understand what
they're looking at. Please refer to the Linux Foundation's [Generative AI Policy](https://www.linuxfoundation.org/legal/generative-ai)
for additional guidance.

### Commits

When AI helped author a commit, add an `Assisted-by:` trailer naming the tool:

```
Assisted-by: Claude Code <noreply@anthropic.com>
```

Please don't use `Co-authored-by:` for AI tools (this is blocked by our branch protections).
The DCO sign-off is a statement made by a person, so co-authorship should reflect the humans
involved.

### PRs, issues, and comments

If an AI generated or largely drafted a PR description, issue, or comment,
add a 🤖 so it's clear which text is AI-generated and which is yours.

### Understanding what you contribute

Whether a change is hand-written or AI-assisted, the goal is the same: you
should understand it well enough to walk someone through it. A good rule of
thumb is to imagine explaining the change months from now. You might not
remember every function name, but the reasoning, the design, and the
packages it relies on should still feel like yours.

If a change gets that kind of understanding, it's in good shape. If it
doesn't yet, it's worth spending a bit more time with it before asking for a
review.
