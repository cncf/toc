# Stream plan: protocol and communication interoperability

Technical chapter: [Chapter 02](../02_Protocol_and_Communication_Interoperability.md)
Stream owner: Moeez Khan (@MuhammadMoeezKhan), Independent; volunteered in `#initiative-distributed-agentic-systems` on November 5, 2026, lazy consensus to November 9
Team: Moeez Khan (@MuhammadMoeezKhan), owner, confirmed; Aman Singh (@amansinghoriginal), contributor, confirmed; three contributor seats open (see section 2)
Status: scoping
Last updated: 2026-12-15
Next walkthrough: December 17, 2026 session

## 1. Purpose and intended outcome

On Kubernetes, agents call tools over MCP and other agents over A2A, and some of those calls carry payment authorization as AP2 mandates. Agents may also reach models through a provider-neutral interface such as Open Responses. Kubernetes already tells a caller where an endpoint is. It does not tell the caller what that endpoint can do, how the two sides authenticate and authorize each other, whether its contract is still the one the caller validated against, or what happened when a call failed partway. This chapter helps platform engineers, gateway and runtime implementers, and protocol maintainers decide:

- which protocol fits which interaction (using a tool, delegating a task to another agent, carrying payment authorization, calling a model), and when one flow combines them;
- where agent and tool capabilities are registered and discovered in a cluster, and how they stay current;
- where payload schemas and protocol versions are validated (caller, gateway, or server), and at what cost;
- which guarantees each protocol actually provides, and which the platform must add, especially for failures and outcomes that are uncertain after a lost response;
- what each protocol specifies for authentication and authorization, and what the platform must add (enforcement is led by chapter 06).

What differs from distributed systems generally: capabilities are described for a model and discovered at runtime (a model reads a tool's description and input schema to decide whether to call it); contracts change while clients are connected (a tool server changes a tool's input schema after a client cached the tool list, or an agent updates its Agent Card while callers still use a cached copy); interactions can be long-running tasks with interrupted states (an A2A task waiting for input or authorization); capability metadata is mostly self-declared by the server; and a lost response to a side-effecting call leaves an outcome the caller cannot infer (the tool placed the order, but the reply never arrived).

Minimum useful outcome for v0.1, within about 1.5 pages:

1. A responsibility comparison of MCP, A2A and AP2, plus a note on Open Responses, with pinned versions: what each specifies for discovery, contract and schema, version negotiation, authentication and authorization, long-running work, and failure representation, and where each contract stops.
2. Discovery and validation patterns for a single cluster, with their failure behavior, walked through the shared reference scenario, which is also the chapter's one simple example of the protocols used together.
3. A short list of evidence-backed interoperability gaps for chapter 08.

The chapter does not design protocols. It describes what the specifications define and what a Kubernetes platform needs to support them natively.

## 2. Team and expertise

| Person / handle | Expertise / perspective | Intended contribution | Participation |
|---|---|---|---|
| Moeez Khan (@MuhammadMoeezKhan) | MCP specification and client/server behavior under failure: lost responses, retries, partial results | Owner; scope, MCP column, failure representation, drafting, coordination | Confirmed |
| Open seat | A2A implementation experience | A2A column of the responsibility comparison (Agent Card discovery, task states, errors); review | Open |
| Open seat | Transport and streaming in MCP and A2A (reviewed with the chapter 03 owner) | Transport, streaming, and reconnection row: what each specification says; gateway behavior stays in chapter 03 | Open |
| Aman Singh (@amansinghoriginal) | Event-driven execution; chapter 07 owner | Events, notifications, and long-running work; boundary between chapters 02 and 07 | Confirmed |
| Open seat | AP2 or agent payments; registries and naming (MCP Registry, ANS, IETF DAWN) | AP2 column; discovery and naming patterns | Open |

- Missing expertise or perspectives: A2A implementation experience; AP2 or agent-payments practice; registry and naming (MCP Registry, ANS, IETF DAWN); and practitioners running MCP or A2A in production on Kubernetes. Cross-stream reviewers from gateway, runtime, state, and governance.
- Recruitment action: the owner posted a call in `#initiative-distributed-agentic-systems` on November 12, 2026, with a first task per area, and asks practitioners who share use cases through the [use-case template](../use-cases/TEMPLATE.md) to review the comparison. Checkpoint: contributors named by the December 17 session.
- How to join: reply in `#initiative-distributed-agentic-systems` or comment on this plan's pull request with the area you would like to take.
- First task for a new contributor: take one row of the responsibility comparison (for example, how A2A 1.0 and MCP 2026-07-28 represent a failed or interrupted call) and fill it from the primary specification, with section references and anything the specification leaves unsaid. About an hour; the draft table lives in the working document.

Only people who have agreed are listed, by GitHub handle so they are notified of changes. An open seat is filled when someone takes it in the channel or on this plan's pull request.

## 3. Scope and priority questions

- In scope: MCP, A2A and AP2 as used between agents and tools in a cluster; agent discovery and naming; dynamic registration and deregistration; filtering; payload schema and protocol version validation; how each protocol represents errors, interrupted work, and uncertain outcomes. Open Responses is covered as a related model-facing interface, to say where it sits relative to the others.
- Out of scope: implementing a new protocol, selecting a preferred framework, product comparisons, and protocol governance (which belongs to the protocol projects and AAIF).
- Assumptions and terminology: define agent, tool, capability, registry, discovery, contract, and outcome before comparing mechanisms, and align them with chapter 07's shared terms. Note that "protocol session" means different things across versions: MCP 2026-07-28 removed protocol-level sessions that 2025-11-25 had.
- Single-cluster baseline: Kubernetes Service DNS and EndpointSlices give endpoint discovery, not capability discovery. The baseline is agents and tool servers as workloads in one cluster, reached directly or through a gateway.
- Multi-cluster, edge, or disconnected considerations: cross-cluster naming and trust (ANS v2, IETF DAWN), registry unavailability, and static registration for air-gapped sites. Recorded as later investigations; the Agentic Standards already flag the air-gap case.
- Boundaries with other streams (proposed leads, to agree with each owner):
  - Gateway (chapter 03): protocol describes what each specification says about streams, sessions, headers, reconnection, and errors; gateway leads on routing, affinity, retries, timeouts, drain, and proxy behavior (as proposed in #2378). MCP 2026-07-28's removal of `Mcp-Session-Id` and its new `Mcp-Method` and `Mcp-Name` headers affect both chapters.
  - Runtime (chapter 04): runtime leads on who registers and deregisters an agent as Pods come and go; protocol covers what registration metadata contains and how clients learn it changed.
  - State (chapter 05): state leads on durable deduplication and checkpoints; protocol covers what each protocol offers for duplicate detection and retries (for example, A2A `messageId` and MCP request re-issue rules).
  - Governance (chapter 06): governance leads on identity, authorization enforcement, and per-call evidence (6a); protocol covers the security schemes, card signing, and mandates the specifications define. AP2 is covered as a note on the authorization rows of the comparison rather than its own section, because it is in scope only as signed proof, carried with a call, that an agent was authorized to act. Delegation of a payment from one agent to another is out of scope in AP2 0.2 and is not covered here.

| Priority | Question to answer | Intended output | Contributor |
|---|---|---|---|
| v0.1 | Which problems do MCP, A2A and AP2 address, and where do their contracts stop? | Responsibility comparison with pinned versions | Moeez (MCP); help needed for A2A and AP2 |
| v0.1 | How are capabilities registered, discovered, and kept current in a cluster, and what happens when that information is stale or the registry is unavailable? | Discovery patterns and failure considerations | Help needed (registry and naming) |
| v0.1 | Which identifier ties an Agent Card or MCP server metadata to the workload that serves it, so that a runtime inventory record and the card can be joined without a separate declaration step? Neither A2A 1.0 nor MCP ties a card to a Pod or workload today. | Identifier guidance, agreed with chapter 06's runtime inventory (6c, [#2388](https://github.com/cncf/toc/pull/2388)) | Moeez, with governance (6c) |
| v0.1 | Where are payload schemas and protocol versions validated, and what does each placement cost? | Validation decision guidance | To agree |
| v0.1 | How does each protocol represent errors, interrupted work, and outcomes that are unknown after a lost response, and what must the platform add? | Failure representation comparison (the stream's shared-scenario question) | Moeez |
| v0.1 | Which interoperability needs remain unmet by the specifications and current integrations? | Evidence-backed findings for chapter 08 | All |
| Later | How do naming, trust, and discovery work across clusters and organizations? | Extension questions and evidence needs | Help needed |

## 4. Starting knowledge and sources

| Source / project | Relevant section or capability | Why it matters / question informed | Version / date and evidence limitations |
|---|---|---|---|
| [Cloud Native Agentic Standards](https://www.cncf.io/blog/2026/03/23/cloud-native-agentic-standards/) | Control and communication (tools and services, schema validation, discovery and agent registries); Security (agent identity, tenancy, data access) | Baseline to reference, not restate | Published March 23, 2026. Recommends OWASP ANS, which has since moved to IETF drafts |
| [MCP specification](https://modelcontextprotocol.io/specification/2026-07-28) | Stateless requests, `server/discover`, `Mcp-Method` and `Mcp-Name` headers, cacheable list results, error codes, tool annotations as untrusted hints | Contract, discovery freshness, validation points, failure behavior | Revision 2026-07-28; many deployed servers still speak 2025-11-25, so record both where behavior differs |
| [A2A specification](https://a2a-protocol.org/latest/specification/) | Agent Card and `/.well-known/agent-card.json`, card signing (JWS), task states, errors, version negotiation, `messageId` deduplication | Agent discovery, contract, interrupted and failed tasks | 1.0 (v1.0.0 March 12, 2026; v1.0.1 May 28, 2026); documented capability |
| [AP2](https://github.com/google-agentic-commerce/AP2) | Checkout and Payment Mandates (SD-JWT), roles, verification rules | Delegated authorization carried over agent protocols | v0.2.0, April 28, 2026; defines a security layer inside a commerce protocol, not transport or discovery |
| [Open Responses](https://www.openresponses.org/specification) | Model-facing interface: items, streaming events, tool calls, error types | Where a model interface ends and agent and tool protocols begin | Spec 2026-04-24; joined AAIF October 22, 2026 |
| [MCP Registry](https://github.com/modelcontextprotocol/registry) and its generic registry API | Server metadata (`server.json`), versions, status, subregistries | One registry pattern for tool servers | Preview; API v0.1 frozen since October 2025; v1.8.8, November 6, 2026 |
| [IETF DAWN working group](https://datatracker.ietf.org/wg/dawn/about/) and [ANS v2 draft](https://datatracker.ietf.org/doc/draft-narajala-courtney-ansv2/) | Initial discovery of agents with names (DNS, mDNS); DNS-anchored agent identity with a transparency log | Naming, cross-domain discovery, and the Standards' ANS recommendation | DAWN chartered 2026; ANS v2 is an individual draft, -02 of October 26, 2026; neither is a standard yet |
| [AGNTCY Directory](https://github.com/agntcy/dir) and [OASF](https://github.com/agntcy/oasf) | Distributed announce and discovery; agent record schema | A second registry approach to compare | Directory v1.8.0, October 15, 2026; OASF 1.1.0, July 10, 2026; not yet reviewed in depth |
| [Kubernetes Services and DNS](https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/) | Endpoint discovery | Baseline for what the cluster already provides | Endpoint, not capability, discovery |
| [kagent](https://github.com/kagent-dev/kagent) | `Agent` and `RemoteMCPServer` custom resources | One Kubernetes-native registration pattern | v1.0.0, November 9, 2026; one implementation among several, not an endorsement |
| [Kubeflow agentic RAG write-up](https://github.com/cncf/endusers/issues/2114) | MCP tools and A2A routing behind a gateway on Kubernetes | Practitioner evidence for discovery, validation, and gateway placement | Pending: still a draft for community review, so it is used as a use case only once its authors publish it as a production system |

- Which Agentic Standards recommendations apply, and what are we adding? The Standards ask teams to standardize tool access protocols, validate payloads with JSON Schema, Protobuf or OpenAPI, use Kubernetes-native DNS, service mesh, or purpose-built registries for discovery, consider static or multicast registration when air-gapped, and use a verifiable naming system such as ANS. This chapter adds which specification versions provide what, where in a cluster validation and discovery run, how discovery stays current and fails, and how failures and unknown outcomes are represented across protocols.
- What do Kubernetes and existing projects already provide? Endpoint discovery (Services, DNS, EndpointSlices), workload identity and mTLS through service meshes, and custom resources for declaring agents and tool servers. Still uncertain: capability metadata freshness, cross-namespace discovery policy, and who checks that declared capabilities match behavior.
- Where do sources disagree? The Standards point to OWASP ANS while naming work has moved to IETF (ANS v2, DAWN). Gateway framing written against MCP sessions predates their removal in 2026-07-28. AP2 0.2 describes itself both as an extension for A2A and MCP and as a layer inside a commerce protocol. Upstream contacts to approach: MCP maintainers and the MCP Registry working group, A2A maintainers, and DAWN participants.

## 5. Milestones and substantive work

Targets below are the owner's own; contributor targets are agreed with them before they are added.

| Milestone / output | Responsible contributor(s) | Target checkpoint | Status | Issue / PR |
|---|---|---|---|---|
| Initial scope and team plan | Moeez Khan | December 3, 2026 session (November 19 was cancelled) | In review | This pull request |
| Chapter 02 bullet outline and draft responsibility comparison | Moeez Khan; reviewers to agree | Outline December 3; comparison reviewed December 17 | In progress | Working document tab; issue to create after December 3 |
| Discovery, validation, and failure patterns on the shared scenario | Moeez Khan; contributors to agree | December 17, 2026 | Planned | Issues to create after December 3 |
| First useful chapter draft | Moeez Khan; contributors to agree | January 14, 2027 session | Planned | PR to chapter 02 |
| Architecture and gap-analysis inputs | Moeez Khan; with chapter 07 (Aman Singh) and the chapter 08 owner, to agree | January 28, 2027 | Planned | Not yet created |
| Cross-stream review and integration | Moeez Khan; affected stream owners | February 2027 sessions; chapter final before the v0.1 release review, ahead of KubeCon + CloudNativeCon Europe, March 2027 | Planned | Not yet created |

Drafting through December happens in a tab of the [working document](https://docs.google.com/document/d/1bRWy8vhke16mMhpPlEE_Dv71fTmkRWG-4Cy1hdTHUb0/edit) so contributors can comment freely. The reviewed result moves into the chapter file by pull request from January.

## 6. Current biweekly walkthrough: December 3, 2026

- What changed or did we learn? An owner volunteered on November 5 and this plan opened. The protocol table at the November 8 Maintainer Summit asked: "When an agent in your cluster calls a tool or another agent over MCP or A2A, how does it know what it's allowed to call, and whether a call that timed out actually ran?" Answers will be added when shared.
- What concrete material can we walk through? The chapter 02 bullet outline and a draft responsibility comparison, plus the shared scenario: the coordinator finds the specialist through its Agent Card and calls an MCP tool whose response is lost. What does each specification say happens next?
- Which recommendation, assumption, or boundary needs feedback?
  - Where do protocol guarantees end and gateway responsibilities begin for streams and sessions, given MCP 2026-07-28 is stateless?
  - Should AP2 get its own short section or a note, given payments sit outside the shared scenario?
  - Is Open Responses in chapter 02's scope beyond a positioning note?
- What is blocked, and what help is needed? Contributors for A2A, AP2, and registry and naming; practitioner reviewers.
- What will we bring to the next meeting? The comparison reviewed by at least one contributor per protocol column (owner; December 17).
- Related issues, PRs, or meeting notes: [creation issue #1746](https://github.com/cncf/toc/issues/1746); [chapter 07 skeleton, #2367](https://github.com/cncf/toc/pull/2367); [6a outline, #2369](https://github.com/cncf/toc/pull/2369).

## 7. Findings and integration: develop progressively

No findings are established yet. The rows below are candidate investigations drawn from specification text; none has been demonstrated or reviewed.

| Finding / pattern / open gap | Evidence and limitations | Related streams / coordination needed | Destination / next action |
|---|---|---|---|
| Session-based routing assumptions are version-dependent | MCP 2026-07-28 changelog removes protocol sessions and `Mcp-Session-Id`; documented only | Gateway (lead) | Agree wording with chapter 03 (framing text proposed in #2378) |
| Neither MCP nor A2A requires an idempotency key for side-effecting calls | A2A 1.0 section 3.3.1: agents "may utilize the messageId to detect duplicate messages"; MCP 2026-07-28: a client re-issues a request lost on a broken stream "as a new request with a new request ID"; documented only | State, governance (6a attempt identity), gateway (retry rules, #2378) | Investigate with fault scenarios; candidate chapter 08 interoperability gap |
| Capability metadata is self-declared | A2A Agent Cards can be signed (JWS) for authenticity, which does not establish behavior; MCP tool annotations are hints to treat as untrusted unless the server is trusted; documented only | Governance | Investigate; decide whether this is guidance or a gap |
| No Kubernetes-native capability registry; several registry designs coexist | Kubernetes Services, MCP Registry generic API, AGNTCY Directory, custom resources; documented only | Runtime (registration lifecycle) | Pattern comparison for chapter 02; possible gap |

For each substantive pattern the chapter uses: Problem, Context, Approach, Alternatives and trade-offs, Failure behavior, Evidence, Related streams.

### Reference architecture handoff

Proposed input to [chapter 07](../07_Reference_Architecture.md): component roles (capability registry, Agent Card or server metadata endpoint, schema and version validator, protocol-aware intermediary) and the discovery and call flows for the shared scenario, with decision points and failure behavior. Also align chapter 07's "protocol session vs. network connection" term with MCP 2026-07-28. To review with Aman Singh.

### Gap-analysis handoff

None proposed yet. Candidate gaps are listed in the table above and go to [chapter 08](../08_Gap_Analysis_and_Recommendations.md) only with evidence, the existing capability and its limitation, the gap type (documentation, implementation, interoperability, or specification), and a suggested upstream destination (for example, the MCP or A2A projects, or IETF DAWN), without implying acceptance.

## 8. Review and readiness: use later

Uses the [common readiness checklist](./TEMPLATE.md#8-review-and-readiness--use-later). No items are checked; this plan has not been reviewed.
