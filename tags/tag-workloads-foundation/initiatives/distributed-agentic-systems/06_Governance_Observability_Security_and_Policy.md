# 6. Governance, observability, security and policy

Status: outline. Owner: Elankumaran Srinivasan.

- OpenTelemetry GenAI semantic conventions and spans; metrics, events, logs and traces; baggage
- LLM cost, token and latency tracking. Gap: these numbers are not comparable across implementations today, so an operator cannot bound spend from telemetry
- Policy and compliance as code, with OSCAL Compass as one implementation (Anca Sailer)
- 6a. Verifiable per-call evidence (subsection, proposed by Sankalp Gilda): independently verifiable records of gateway behavior that third parties can audit; vendor neutral, anchored on in-toto and the OWASP agent control work
- 6c. Runtime inventory (subsection, proposed by Glen Messenger): which agent workloads are running and which models, providers and tools each one uses, derived by a component the agent does not control and graded by how each fact is known; vendor neutral, anchored on the Cloud Native Agentic Standards and CycloneDX ML-BOM

## 6c. Runtime inventory

Status: outline. Author: Glen Messenger.

A runtime inventory answers which agent workloads are running in a cluster and which models, providers and tools each one uses. It is a different thing from a registry: a registry records what was approved, an inventory records what is there. An agent that runs without being registered appears only in the second.

Each requirement is a checklist item plus one line on how an implementer checks it.

- [ ] R1. Derived, not self-declared. The inventory is produced by a component the agent workload does not control, from the workload's own specification and observed state. It needs no label, annotation or sidecar from the workload, and it only reads. Check: deploy an agent workload that carries no inventory metadata and it appears; a label the workload sets on itself cannot remove it or change what is recorded.
- [ ] R2. Every fact says how it is known. Each recorded attribute (model, provider, agent framework, tool endpoint) carries where it was read from and a grade: declared in a typed field, inferred from a pattern, cryptographically verified, or unresolved. Check: for any attribute a reader can find the field it came from, and an inferred value never reads as declared or verified.
- [ ] R3. One record per controlling workload. The unit is the object the operator wrote (an agent, a sandbox, a deployment), not the pod. Replicas, warm pools and operator-created children roll up under it, and the record's identity does not depend on which API version was read. Check: scale the workload from one replica to ten and the inventory still holds one record for it.
- [ ] R4. Unknown is recorded, and the boundary is declared. A workload that looks like an agent but whose model or provider cannot be determined is listed as unresolved, not omitted. The inventory states which kinds, namespaces and sources it reads and which it does not. Check: an agent that fetches its model configuration at run time appears with that attribute unresolved, and the declared boundary names what was not examined.
- [ ] R5. Identity is joinable. The same identity is available as a dimension keyed by namespace and pod, so that usage, cost (6b) and evidence (6a) records can be attributed to an agent and a model without the workload labelling itself. Check: join a pod-keyed usage series to the inventory and obtain totals per model; a pod that uses two models counts towards each and does not break the join. A workload identity issued from attributes observable on the running workload is one deployed form of this: a [SPIFFE](https://spiffe.io/docs/latest/spire-about/spire-concepts/) ID whose selectors are the namespace, service account, pod label or container image, which the Standards' security section asks for per agent instance. A pod-keyed telemetry dimension is another.

Patterns, each with its blind spots declared: derivation from workload specifications and owned pods (does not see configuration fetched at run time, containers injected at admission, or agents outside the cluster); typed agent resources that declare a model and provider (cover only workloads that use that resource, and say what was configured, not what ran); observation at a gateway (sees the models actually called, misses traffic that does not pass through it); reconciliation against a registry of approved agents (the difference between the two is the unregistered set).

The inventory is one answer to the open question in 6a: it is a population supplied by a separately controlled component (6a R4), against which a completeness claim about per-call records can be checked. A workload present in the inventory with no records is visible as a gap.

How an implementer checks it today: [k8s-aibom](https://github.com/GoogleCloudPlatform/k8s-aibom) derives one graded record per workload and exports the identity as pod-keyed metrics; [kagent](https://github.com/kagent-dev/kagent) and [Agent Sandbox](https://github.com/kubernetes-sigs/agent-sandbox) define typed resources an inventory can read as declared sources; [agentregistry](https://github.com/agentregistry-dev/agentregistry) is a registry to reconcile against. Other implementations are welcome beside these; the requirements define the subsection.

Builds on: the [Cloud Native Agentic Standards](https://www.cncf.io/blog/2026/03/23/cloud-native-agentic-standards/) ("Maintain a registry of validated agents and track who launched the agent, when, and what permissions it has"; "Model provenance and telemetry of the models across the LLMOps lifecycle"), CycloneDX ML-BOM as a record format ([ECMA-424](https://ecma-international.org/publications-and-standards/standards/ecma-424/), 2nd edition, December 2025, which is CycloneDX 1.7; the 1st edition, June 2024, is CycloneDX 1.6), the [OpenSSF model signing specification](https://github.com/ossf/model-signing-spec) for the verified grade, and the [OpenTelemetry GenAI semantic conventions](https://opentelemetry.io/docs/specs/semconv/gen-ai/) for the attribute names an identity dimension should align with.

Open: how tools and MCP servers an agent can reach are recorded when they are configured outside the cluster, whether the inventory record and the agent card of chapter 2 share an identifier, and how an inventory spans clusters.
