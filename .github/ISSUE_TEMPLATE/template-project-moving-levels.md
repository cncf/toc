---
name: Project Level Change Checklist
about: This template outlines the steps to be completed when a project moves between maturity levels (e.g., Sandbox to Incubating).
title: "[LEVEL CHANGE] $PROJECT"
labels:
- kind/moving-levels
- toc
---

# Project Moving Levels Checklist

This template outlines the administrative steps required when a project moves from one maturity level to another (e.g., Sandbox to Incubating, Incubating to Graduated). Evidence maintained under the [Continual Project Lifecycle Framework](https://github.com/cncf/toc/blob/main/operations/continual-project-lifecycle.md) should be updated as part of completion.

- **Project Name:** $PROJECT
- **New Maturity Level:** $NEW_LEVEL
- **Project moving levels PR:** #

---

## Administrative Checklist

- [ ] TOC vote passed 
- [ ] Moving levels PR merged 
- [ ] Public lifecycle record updated with the new level, date, and latest review artifacts
- [ ] Adopter evidence and Third Party Security Review status recorded in the public lifecycle record
- [ ] If a completed Third Party Security Review exists, store the public audit in the project's `cncf/toc` folder and link it from the public lifecycle record and `.project` metadata
- [ ] If moving to Graduated, establish the Graduation level refresh baseline and record the public refresh indicator (`Graduated: Refreshed YYYY-MM`) when the refresh is complete
- [ ] Email Formation team to move the project's level in PCC.
- [ ] Ensure the project is in Google Group mailing lists maintainers@cncf.io
- [ ] Update the project's level and maintainer list in the aggregated [CNCF maintainer list](https://maintainers.cncf.io/).
- [ ] Move the project to its new level on the [CNCF Landscape](https://github.com/cncf/landscape/blob/master/landscape.yml).
- [ ] Move the project to the new level in [Clomonitor](https://github.com/cncf/clomonitor/blob/main/data/cncf.yaml)
- [ ] Move the project to the new level in Devstats
- [ ] Move artwork in [cncf/artwork](https://github.com/cncf/artwork) 
- [ ] Move project in maintainer spreadsheet
- [ ] Sent email to CNCF PR team for marketing the change
- [ ] Run CNCF Calendar update automation

