# Lifecycle Signal Method

- **Status:** Published with the CNCF Continual Project Lifecycle Framework
- **Owner:** CNCF TOC
- **Operational support:** CNCF staff, with LFX Insights as the primary continuous signal source
- **Adoption date:** 2026-12-17

This document describes how lifecycle signals are collected, mapped to criteria, thresholded, and routed to TOC action. It does not create maturity criteria and does not change the TOC vote.

## Source of truth and privacy boundary

The project folder in `cncf/toc` is the source of truth for public lifecycle artifacts. A project's `.project` repository may link back to those artifacts but does not replace them.

Public artifacts include:

- `projects/<project-folder>/lifecycle/lifecycle-record.md`;
- `projects/<project-folder>/lifecycle/due-diligence/YYYY-QN.md`;
- public reviews, security assessments, audits, and remediation issues linked from those records.

Private working views may contain:

- project-specific readiness bands;
- draft judgments and pre-engagement gap analysis;
- reviewer confirmation notes;
- private interview notes;
- unpublished security findings;
- private Service Desk tickets.

Private working views are not committed to `cncf/toc` and are not linked from public records.

## Signal categories

| Category | Examples | Primary source |
|---|---|---|
| Project metadata | Maturity level, acceptance date, repositories, website, subprojects | `cncf/toc` project folder, `.project` metadata |
| Governance and maintainers | Governance documents, maintainer list, affiliations, org-balance mechanism | Project repositories, Governance Review, LFX Insights |
| Community | Contributors, contributing organizations, meetings, communication channels | Project repositories, LFX Insights |
| Engineering and release | Roadmap, architecture, release process, release cadence, activity trends | Project repositories, LFX Insights |
| Security | Security reporting, response roles, self-assessment, joint assessment, Third Party Security Review, OpenSSF badge | Project repositories, OpenSSF, TAG Security, public audit |
| Adoption and ecosystem | Adopters, case studies, reference architectures, integrations, dependency exposure | Project repositories, CNCF case studies, End User TAB, LFX Insights |
| Lifecycle artifacts | Application, due diligence, reviews, prior decisions, public guidance issues | `cncf/toc` project folder |
| Adopter evidence | Interviews, approved summaries, publication approval, evidence freshness | Lifecycle record, approved interview summaries |

## Criteria mapping

The public lifecycle method maps signals to the published application and Due Diligence criteria. It does not introduce new maturity requirements.

| Criteria area | Evidence used |
|---|---|
| Application process | Application links, optional General Technical Review, optional Governance Review, vendor-neutrality evidence, required documentation |
| Governance and maintainers | Governance documents, maintainer lifecycle, maintainer list and affiliations, org balance, Code of Conduct |
| Contributors and community | Contribution process, communication channels, meetings, contributor activity and recruitment |
| Engineering principles | Project scope, use cases, roadmap, architecture, release process, release history |
| Security | Security reporting and response, access controls, self-assessment, joint assessment, Third Party Security Review, OpenSSF badge |
| Ecosystem and adoption | Public adopters, verified adopter evidence, integrations, compatibility, TOC verification |
| Specification projects | Independent implementations, version stability, conformance, spec governance, implementer interviews |

## Thresholds used

Thresholds are used for package completeness and triage. They are not maturity decisions.

| Threshold | Applies to | Action |
|---|---|---|
| Signal generated in the current quarter | All automated signals | Otherwise mark the signal `stale` and refresh it |
| Required public link present and reachable | Mapped criteria evidence | Otherwise mark the artifact `missing` |
| Sources agree | Any signal with multiple sources | Otherwise mark the signal `conflicting` and require reviewer verification |
| Material change from the previous package | Any signal | Mark `changed` and include it in cohort review |
| Required review or assessment status is known | General Technical Review, Governance Review, security assessments, Third Party Security Review | Otherwise mark status `unknown` or `not requested`; do not infer a pass |

Any numeric signal threshold added in the future must be documented in this file before automation uses it to flag a project for review. A threshold may trigger human review; it may not directly change a project's maturity level or status.

## Path from signal to action

1. **Collect.** CNCF staff automation collects public metadata, artifact links, LFX Insights signals, and public review status.
2. **Normalize and compare.** The automation records dates, source links, changes, stale data, missing data, and conflicting data.
3. **Generate the package.** A Due Diligence package is generated for every project in the quarterly cohort.
4. **Open public comment.** CNCF staff posts the package in a public issue and opens a two-week comment period. The issue is linked from the application and lifecycle record.
5. **Review the cohort.** After public comment closes, the TOC reviews the packages together, adjudicates comments, verifies evidence, interprets criteria, and applies judgment.
6. **Choose an action.** The TOC may take no action, conduct maintainer outreach, provide guidance, invite formal level movement, identify support needs, request a Service Desk Third Party Security Review, open a remediation issue, or schedule a Graduation level refresh.
7. **Publish the decision.** Once a project has been engaged and public tracking is appropriate, the public lifecycle record captures the movement decision, public rationale, and public remediation links.

## Public artifacts

- [Continual Project Lifecycle Framework](continual-project-lifecycle.md)
- [Public lifecycle record template](toc-templates/template-lifecycle-record.md)
- [Graduation level refresh template](graduation-level-refresh-template.md)
- [TOC Due Diligence guide](dd-toc-guide.md)

## Change control

Changes to signal categories, criteria mapping, thresholds, or the action path are proposed in `cncf/toc` and remain subject to TOC review. They do not change maturity criteria unless the criteria documents themselves are changed through the existing TOC process.
