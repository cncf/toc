# Vendor-neutral Coding Harness for CNCF Contributors

https://github.com/cncf/toc/issues/2162

Exploring a vendor-agnostic agentic harness to help CNCF maintainers use AI coding tools without locking their workflows to a single vendor, model, or ecosystem.

Status: completed. TAG Developer Experience evaluated eight CLI coding harnesses and published a blog post and evaluation matrix. The work continues in [#2313](https://github.com/cncf/toc/issues/2313).

## Initiative description

As CNCF maintainers and contributors gain access to AI-assisted coding tools through OSS and CNCF perks, there's a growing risk of tool sprawl and vendor lock-in. Vendors don't always guarantee how long these subscriptions will last, and maintainers who adopt tools like GitHub Copilot, Claude, or Codex as their primary agentic harness can end up tied to a specific ecosystem.

The issue isn't just the model, it's the workflow. These tools bundle the model, agent logic, and execution patterns together. Switching tools often means reworking how you build, review, and iterate on code. This initiative proposes exploring a vendor-agnostic agentic harness that separates the workflow from the model. The goal is to give maintainers a consistent interface that works across providers, supports existing tools, and stays flexible as new ones emerge.

A shared harness would make it easier to switch models without changing how you work, and to mix and match models depending on the task. It also helps reduce fragmentation across projects and makes workflows more sustainable over time.

Some options to explore include Opencode, Nanocoder, and Pi, along with identifying gaps where new approaches may be needed.

## Deliverable(s) or exit criteria

* Example repo(s) for each vendor-agnostic option
* Blog post on the CNCF blog and other platforms that have reach to CNCF project maintainers
* Optional: Maintainer track/summit presentation in Kubecon Salt Lake 2026

## Join the initiative

- Join our slack channel `#initiative-vendor-agnostic-harnesses`
- Meeting notes: https://docs.google.com/document/d/1Kh4vslpMjTxUwibabAPHkc3gAn3x78wi9VNfIrC2F7E/edit

## Deliverables

- [X] **Blog post**: [Choosing a vendor-neutral AI coding harness](https://www.cncf.io/blog/2026/12/07/choosing-a-vendor-neutral-ai-coding-harness/) ([markdown copy](BLOG.md))
- [X] **Evaluation matrix**: [PDF](https://www.cncf.io/wp-content/uploads/2026/12/Vendor-neutral-coding-harnesses-evaluation-matrix-one-table-per-page.pdf)
    - Compares Claude Code, Codex, OpenCode, Pi, Goose CLI, Cline, Cursor CLI and Copilot CLI against the blog's criteria. It is a snapshot, not a ranking. The PDF includes the evaluation methodology.
- [ ] **Example repo(s)**: carried into the follow-up initiative [#2313](https://github.com/cncf/toc/issues/2313)
- [ ] **KubeCon maintainer track talk** (optional): not pursued

## Follow-up

The work continues in [Interoperability best-practices for AI agents harnesses (#2313)](https://github.com/cncf/toc/issues/2313). It covers best practices that let a repository's agent configuration work across as many harnesses as possible. It will deliver a shared example repository and a whitepaper on interoperability gaps.

## Contributors

- Julien Semaan (lead)
- Daniel Oh (IBM)
- Robert Glenn (Scale The Vibe)
- Savitha Raghunathan (Red Hat)
- Sudhanshu Prajapati (Improving)
- Wendy Ha (SEEK)
