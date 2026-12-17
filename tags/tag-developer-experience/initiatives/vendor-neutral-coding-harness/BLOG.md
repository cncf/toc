# Choosing a vendor-neutral AI coding harness

Author: Julien Semaan (VP of R\&D @Kubex \| TAG DevEx Tech Lead)

Published: December 7, 2026 on the [CNCF blog](https://www.cncf.io/blog/2026/12/07/choosing-a-vendor-neutral-ai-coding-harness/)

AI coding agents are quickly becoming part of the maintainer toolchain. For many developers, the question is no longer whether to use an agent, but which coding harness to choose.

A coding harness connects an AI model to the developer's environment. It determines what context the model receives, which tools it can execute, what permissions it has, and whether workflows can run unattended in CI or other automation.

Eligible maintainers and contributors have access to vendor-sponsored AI tooling programs and subsidized subscriptions. However, access varies across the community, and contributors don't necessarily have access to the same models or services as maintainers.

A harness that supports multiple models and providers lets developers keep their existing tools, configuration, and workflows as their model preferences or access change. Instead of adopting a new development environment for every model, they can reuse the one they already know.

For CNCF projects, this raises a broader question: how can maintainers and contributors choose coding harnesses without unnecessarily tying themselves to a single vendor?

## Vendor neutrality is not a checkbox

It is tempting to classify a tool as vendor-neutral because it is open source or because it supports models from several providers. Neither tells the whole story.

There are several separate things we found worth looking at when choosing a harness.

* Can you use subscriptions or models from more than one provider?  
* Is the harness itself open source, and who governs it?  
* Does it support common project conventions such as `AGENTS.md` and MCP configuration?  
* Can it isolate commands and code execution?  
* Can it run headless in CI?  
* Can developers change models or providers without rebuilding their workflow?

These can point in different directions. A proprietary harness may support models from several vendors and implement open conventions. An open-source harness may still depend heavily on one provider, or leave capabilities such as sandboxing to external tools.

Our conclusion is vendor neutrality cannot be treated as a yes or no.

## What we evaluated

The evaluation was performed by [TAG Developer Experience](https://contribute.cncf.io/community/tags/developer-experience/) and CNCF contributors.

We applied the questions above to a sample of current CLI coding harnesses used within the community: Claude Code, Codex, OpenCode, Pi, Goose CLI, Cline, Cursor CLI, and Copilot CLI.

The goal was not to rank them or pick a winner. The matrix is a snapshot of how popular harnesses approach these problems today. The criteria are more useful than any ranking because the tools themselves are changing quickly.

## What the evaluation showed

**Note**: Our evaluation matrix is a snapshot of the tools available at the time of writing. The landscape of agentic harnesses changes very rapidly and the evaluation process is the part we expect to last. You can see the full results on [how each of the harnesses we evaluated matches against the criteria here](https://www.cncf.io/wp-content/uploads/2026/12/Vendor-neutral-coding-harnesses-evaluation-matrix-one-table-per-page.pdf).

A few patterns were consistent across the tools we tested:

**Provider choice and provider portability are different things.** Some harnesses connect directly to multiple providers. Others are centered on one provider but can use proxies or compatible APIs. Some expose models from several vendors through a single commercial subscription. All three provide model choice, but they create different dependencies.

**Automation, approval controls, and isolation are separate considerations.** Running headlessly does not necessarily mean a harness can execute actions without approval, or that those actions run in an isolated environment. Some harnesses provide these controls directly, while others rely on containers, plugins, or external infrastructure.

**Open conventions are becoming common, but implementations still differ.** Two harnesses might both support AGENTS.md and MCP while requiring different configurations for MCP servers, credentials, and tool permissions. Supporting the same conventions does not necessarily mean a workflow can move between harnesses unchanged. For example, we’re keeping an eye on projects such as [omnigent.ai](https://omnigent.ai/) that aim to make harnesses interchangeable more easily.

In the end, open source did not predict any of these capabilities on its own. Open-source and proprietary harnesses both had strengths and gaps across the criteria, and there is no single axis that tells you how portable and vendor-neutral a harness is.

## Open source matters, but it is not the only thing that matters

For CNCF projects, there are good reasons to prefer open source and open standards. But making the decision purely on this can hide practical dependencies elsewhere in the stack.

An open-source harness can still lack capabilities a project depends on. A proprietary harness can still implement conventions that make it easier to move away later.

The useful question is not simply "is this open source?" but "what are we depending on, and how difficult would it be to replace?"

## Choose with an exit plan

The evaluation also gave us a simple way to think about future harnesses.

| Area | What to look for |
| ----- | ----- |
| Provider independence | Can it connect directly to more than one provider, or does that require a proxy or another service? |
| Model access and billing | Can contributors use subscriptions they already have, or must they adopt the harness vendor's service? |
| Ownership and governance | Is the harness open source? Who controls its roadmap, licensing, and distribution? |
| Interoperability | Does it support shared conventions such as `AGENTS.md` and MCP, and how portable is the configuration? |
| Execution control | What can the agent execute, and is isolation built in or provided externally? |
| Automation | Can the same workflow run headlessly in CI or other automation? |
| Exit cost | If the project changed harnesses tomorrow, what configuration, integrations, or workflows would need to change? |

Not every project will weigh these equally. The key is to decide which ones matter before choosing a harness, and to distinguish native support from something that works only through an additional component or workaround.

For CNCF maintainers, the strongest form of vendor neutrality may simply be the ability to change your mind and support contributors regardless of their choice of harness.

If a project standardizes its instructions, tool integrations, and automation around concepts that several harnesses understand, replacing one becomes easier. It also gives contributors more freedom to use the tools they are comfortable with instead of forcing the whole community onto one client. As a maintainer, make sure you have documentation and examples around how a harness must be set up by maintainers and contributors to work efficiently with your project.

This initiative and evaluation were driven by the TAG Developer Experience community, with valuable contributions, reviews, and discussions from Daniel Oh (IBM), Robert Glenn (Scale The Vibe), Savitha Raghunathan (Red Hat), Sudhanshu Prajapati (Improving) and Wendy Ha (SEEK).

For the team behind this initiative, the next step is deciding what a multi-harness interoperability layer should include and which practices can make coding harness choice a developer preference rather than a project-wide requirement. If you’re interested in providing input on how that is possible, join us on `#initiative-vendor-agnostic-harnesses` on the [CNCF Slack.](https://cncf-slack.netlify.app/)
