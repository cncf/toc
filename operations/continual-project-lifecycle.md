# CNCF Continual Project Lifecycle Framework

- **Status:** Adopted by the CNCF TOC
- **TOC vote and adoption date:** 2026-12-17
- **Owner:** CNCF TOC
- **Operational support:** CNCF staff, with LFX Insights as the primary continuous signal source

The CNCF Continual Project Lifecycle Framework is the TOC's operating methodology for preparing movement between CNCF project maturity levels and for refreshing whether Graduated projects continue to meet the Graduation level criteria.

The framework maintains project evidence continuously, uses quarterly readiness reviews to identify projects that are ready or need support, provides proactive next-level guidance, gathers adopter evidence continuously, supports earlier Graduation security review requests, and folds Graduation level refresh into the same lifecycle.

The TOC vote remains the maturity decision point. Continuous evidence prepares a review; it does not replace TOC judgment, public comment, due diligence, or the vote. No project is required to move levels when readiness is identified.

## Scope

The framework applies to projects hosted by the CNCF and to Graduation level refresh. CNCF Sandbox is the required entry point for CNCF onboarding. CNCF staff initializes each project's public lifecycle record when Sandbox onboarding completes. A Sandbox project may immediately apply for Incubation once onboarding is complete and the project meets the Incubation requirements.

The framework does not:

- create a new maturity level;
- change the maturity criteria or expected outcomes for Incubation or Graduation;
- automatically promote, demote, archive, or remove a project;
- publish project rankings or public health scoreboards;
- remove public comment, due diligence, or the TOC vote;
- require a project to move when readiness is identified.

Application-template changes that make General Technical Reviews and Governance Reviews optional are documentation cleanup: those reviews are support artifacts, not maturity criteria or application prerequisites.

## Operating principles

1. **Evidence is maintained, not repeatedly rediscovered.** Due diligence confirms a maintained lifecycle record and resolves remaining gaps rather than starting every review from an empty evidence packet.
2. **Signals inform action; they do not decide by themselves.** Automated or dashboard signals are triage inputs. People verify them, interpret project context, and decide whether action is appropriate.
3. **Readiness is advisory until a formal process starts.** A readiness review may result in outreach, guidance, support, or an invitation to apply. It does not move a project.
4. **The TOC retains maturity decisions.** Sandbox-to-Incubation is objective by default where evidence is objective, but the TOC still confirms interpretation and votes. Graduation remains judgment-centered.
5. **Projects receive support before enforcement.** The same signals that identify advancement readiness can also identify projects that need maintainer outreach, governance support, security support, or recovery-first help.
6. **The method is public; project-specific draft assessments are not public rankings.** The TOC publishes the signal categories, criteria mapping, thresholds where used, and path from signal to action. Project-specific readiness bands and draft assessments remain private until proactive engagement and public tracking are appropriate.

## Public lifecycle record

Each CNCF project has a public lifecycle record at `projects/<project-folder>/lifecycle/lifecycle-record.md`. CNCF staff initializes the record when Sandbox onboarding completes and maintains it with public evidence, artifact links, public review status, public movement decisions, and public security-audit links.

Private readiness assessments remain in private working views. Readiness bands, draft judgments, pre-engagement gap analysis, reviewer confirmation, and pre-engagement reasons are not committed to the public record or linked from it. Once a project has been engaged and public tracking is appropriate, the public record captures the movement decision, public rationale, and public remediation links.

The project folder in `cncf/toc` is the source of truth for lifecycle artifacts. A project's `.project` repository may link back to those artifacts, but it does not replace them or become the canonical copy.

LFX Insights is the primary continuous signal source for private working views. Project metadata, public artifacts, review artifacts, security assessment status, and verified adopter evidence supplement the public record.

The record covers:

- project name, repositories, maturity level, and date accepted into the current level;
- current governance artifacts and governance-review status;
- maintainer list, affiliation currency, and maintainer lifecycle history;
- contributor and maintainer activity signals;
- organizational diversity and dependency signals;
- release cadence and activity trends;
- OpenSSF Best Practices badge and security-posture signals;
- security reporting, self-assessment, joint assessment, and Third Party Security Review status;
- General Technical Review and Governance Review artifacts, where available;
- adopter evidence and verification status;
- prior due diligence and public guidance issues;
- public movement decisions and public remediation tracking.

Use the [lifecycle record template](toc-templates/template-lifecycle-record.md) when preparing or reviewing the public record.

Missing data is marked as missing or unknown. A signal source not returning data is not treated as a passing result.

## Quarterly portfolio readiness review

The TOC reviews the portfolio quarterly. The review covers:

1. Sandbox projects for Incubation readiness.
2. Incubating projects for Graduation readiness.
3. Active Graduation candidates for progress and blockers.
4. Graduated projects for Graduation level refresh and criteria confirmation.

CNCF staff prepares an objective Due Diligence package for each project in the cohort and posts it in a public issue for a two-week public comment period. After the period closes, the TOC, with support from TAG Chairs, Tech Leads, and delegated reviewers, reviews the cohort packages together, adjudicates comments, confirms interpretation-heavy items, and decides which actions are appropriate.

A review may result in:

- maintainer outreach;
- an invitation to begin formal level movement;
- a readiness issue after project engagement;
- proactive next-level guidance;
- identification of review, support, or security needs;
- support for a Service Desk Third Party Security Review request;
- recovery-first support;
- no action.

Readiness review does not move a project. It determines whether the TOC should invite, guide, or support the project.

If readiness is identified but the project does not move, the private readiness assessment records why the project is not ready. After project engagement and when public tracking is appropriate, the public lifecycle record records the movement decision, public rationale, and remediation items linked to issues in the project's repository. If no remediation is required, the public record states that explicitly.

The package records public facts, evidence links, criteria mappings, changes, and missing or conflicting data; it does not assign readiness or make maturity judgments. The TOC records resulting public actions in issues and updates the affected project lifecycle records. A separate portfolio template is not required.

## Level movement

Projects may still apply when they believe they are ready. The TOC may also proactively invite a project after a readiness review. An invitation is not a decision and does not obligate the project to move.

When a project does not move after readiness review, CNCF staff records the decision, the reason movement is not proceeding, and any reason the project is not ready in the project's lifecycle record. Required remediation work is tracked in the project's repository, and each remediation issue is linked from the lifecycle record.

There is no fixed minimum dwell time for Sandbox-to-Incubation when the project meets the Incubation criteria. The TOC still preserves public comment, due diligence, TOC review, TOC judgment, and the vote.

For Sandbox-to-Incubation, criteria are handled as:

| Category | Handling |
|---|---|
| Objective today | Presence, date, badge, link, checklist, or machine-readable signal populated into the lifecycle record |
| Objective with rubric | Populated once the TOC publishes the threshold, method, or project-type calibration |
| TOC judgment | Explicitly highlighted for reviewer confirmation and TOC vote |

Graduation remains CNCF's strongest maturity signal. The lifecycle record prepares objective components, including required artifacts, adopter evidence, security assessment status, Third Party Security Review status, governance documentation, maintainer-affiliation currency, organizational-diversity signals, release and activity signals, and completion of the public DD issue comment period. The TOC continues to judge whether the project demonstrates the intent of Graduation: sustained production adoption, governance survivability, security maturity, project independence, and ecosystem confidence.

When a project is engaged after readiness review, the TOC uses the project's lifecycle-record movement decision and remediation section to provide advisory guidance. Public tracking, when appropriate, uses an issue in the project's repository; the lifecycle record links to that issue.

## Due diligence integration

Due diligence starts from the public lifecycle record. The TOC assignee:

1. confirms the record is current enough for the requested level;
2. verifies project assertions against public evidence and the public record;
3. resolves missing or conflicting data;
4. identifies criteria that require reviewer confirmation;
5. highlights judgment items for TOC review;
6. records findings, recommendations, blockers, and residual risk in the due diligence PR.

General Technical Reviews and Governance Reviews are optional support artifacts. When available, they help the TOC confirm criteria and identify questions earlier. Their absence is not an application blocker and does not replace direct evaluation of the required criteria.

Public DD issue comments, internal review, voting, and announcement processes remain unchanged.

## Adopter evidence

Adopter evidence is maintained throughout the lifecycle rather than collected only after an application opens. Evidence may include:

- adopter interviews;
- CNCF case studies;
- End User TAB reference architectures;
- approved public adopter statements;
- event-window interviews where useful.

A published TAB Reference Architecture or CNCF Case Study may substitute for an individual interview when it demonstrates an independent organization's operational use of the project. Existing evidence may reduce duplicate interviews, but the TOC may still request an update or additional perspectives to cover the current use case, deployment scale, and level being requested.

Private interview notes remain private. Public due diligence cites only evidence approved for public use. The adopter retains final approval of any summary that will be published.

TOC members, TOC emeritus members, End User TAB members, and other TOC-approved reviewers may conduct adopter interviews. Adopter evidence status, freshness, independence, publication approval, and public citations are recorded in the project's lifecycle record. Existing adopter interview templates remain the operational interview aids.

CNCF events may help identify and meet adopters, but adopter evidence is not event-dependent.

## Graduation security reviews

The Third Party Security Review remains required for Graduation. Projects request the review through the [CNCF Service Desk](https://cncfservicedesk.atlassian.net/servicedesk/customer/portal/1). CNCF staff and the TOC coordinate scheduling and funding with TAG Security and Compliance and third-party security partners, considering Graduation readiness and ecosystem impact.

A completed public audit is stored in the project's `cncf/toc` folder and linked from the project's public lifecycle record. The project's `.project` repository links back to the `cncf/toc` artifact. Do not link private Service Desk tickets, unpublished findings, or private working assessments in public Due Diligence.

## Graduation level refresh

All Graduated projects are included in quarterly automated signal monitoring and reviewed in the quarterly portfolio review. A formal Graduation level refresh is completed at least annually, or earlier when signals, community reports, or governance changes require verification. The purpose is to keep the Graduation signal meaningful over time, not to create a new level or a punitive re-application process.

A refresh verifies whether the project continues to meet the Graduation level criteria at the time of the refresh:

- governance diversity and org-balance mechanisms;
- maintainer and contributor sustainability;
- release and engineering maturity;
- security posture and responsiveness;
- production adoption and ecosystem integration;
- vendor neutrality;
- alignment with current project scope and governance;
- specification requirements, where applicable.

Use the [Graduation level refresh template](graduation-level-refresh-template.md). Completed refreshes are stored in the project's `cncf/toc` folder and linked from the project's lifecycle record and `.project` metadata.

A public refresh indicator may record the most recent TOC refresh date, for example:

> Graduated: Refreshed YYYY-MM

The indicator is not a ranking, score, or new maturity level. A missed or pending refresh does not automatically change a project's status.

## Recovery-first health handling

The same lifecycle signals can identify projects that may need support:

- sustained inactivity;
- release-cadence collapse;
- maintainer shrinkage;
- maintainer-affiliation staleness;
- single-organization control emerging after prior diversity;
- security posture gaps;
- lack of maintainer response;
- mismatch between documented governance and actual operation.

A concerning signal is verified first. If action is needed, the TOC uses maintainer outreach, public health or guidance issues where appropriate, governance remediation, and existing archival processes.

No project is archived, demoted, or removed by a dashboard threshold or by TOC inaction. Archival or removal requires the existing explicit TOC process and vote.

See [Project Health Reviews](project-health-review.md), [Governance Remediation](governance-remediation-process.md), and [Project Archiving](../process/archiving.md).

## Transparency and data handling

The [published lifecycle signal method](lifecycle-signal-method.md) defines the signal categories, criteria mapping, public thresholds, privacy boundary, and path from signal to action.

Private dashboards or working views are triage tools, not public scoreboards. Project-specific readiness bands, draft assessments, pre-engagement gap lists, and reviewer confirmation stay in the private working view. The public lifecycle record contains only public evidence, public status, public decisions, and public remediation links.

Public DD issues, application records, due diligence PRs, and TOC votes remain the record of decision.

## Roles and responsibilities

| Actor | Responsibility |
|---|---|
| TOC | Owns the framework, criteria interpretation, due diligence practice, judgment, delegation model, maturity decisions, and final votes |
| CNCF staff / project team | Maintains operational evidence gathering, project metadata, readiness packages, event logistics, maintainer coordination, security review scheduling, and lifecycle automation |
| LFX Insights / tooling owners | Provide primary continuous project signals and tooling support where feasible |
| TAG Chairs, Tech Leads, delegated reviewers | Support governance reviews, technical reviews, subject-matter guidance, and recurring-pattern analysis under TOC purview |
| TAG Security and Compliance | Supports security self-assessment and joint-assessment guidance |
| OSTIF / third-party security partners | Execute independent security reviews when scheduled and funded |
| End User TAB | Provides adopter perspective, conducts adopter interviews where appropriate, and contributes reference-architecture signal; advisory input only |
| TOC emeritus members and other TOC-approved reviewers | May conduct adopter interviews and contribute approved evidence summaries under TOC purview |
| Projects | Decide whether and when to act on guidance or accept an invitation to move |

## Project Reviews transition

The Project Reviews Subproject served as a bridge during the TOC / TAG restructure. Retained review templates and guidance now live in [Project review templates](project-reviews/README.md), and the former subproject metadata is archived at [.archive/project-reviews-subproject](../.archive/project-reviews-subproject/).

The TOC retains ownership of due diligence practice, criteria interpretation, delegation, and maturity decisions. TAG Chairs, Tech Leads, and delegated reviewers support reviews under TOC purview; they are not assigned ownership of maturity decisions.

## Related documentation

- [Project Lifecycle & Process](../process/README.md)
- [Lifecycle signal method](lifecycle-signal-method.md)
- [TOC Due Diligence guide](dd-toc-guide.md)
- [Incubation application template](https://github.com/cncf/incubation/blob/main/.github/ISSUE_TEMPLATE/template-incubation-application.md)
- [Graduation application template](../.github/ISSUE_TEMPLATE/template-graduation-application.md)
- [Project level change checklist](../.github/ISSUE_TEMPLATE/template-project-moving-levels.md)
- [Project review templates](project-reviews/README.md)
- [Project Health Reviews](project-health-review.md)
