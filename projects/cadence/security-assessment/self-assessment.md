# Cadence

# Self-assessment

## Self-assessment outline

### Table of contents

* [Metadata](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#metadata)  
  * [Security links](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#security-links)  
* [Overview](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#overview)  
  * [Actors](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#actors)  
  * [Actions](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#actions)  
  * [Background](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#background)  
  * [Goals](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#goals)  
  * [Non-goals](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#non-goals)  
* [Self-assessment use](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#self-assessment-use)  
* [Security functions and features](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#security-functions-and-features)  
* [Project compliance](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#project-compliance)  
* [Secure development practices](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#secure-development-practices)  
* [Security issue resolution](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#security-issue-resolution)  
* [Appendix](https://github.com/cncf/tag-security/blob/main/community/assessments/guide/self-assessment.md#appendix)

### Metadata

A table at the top for quick reference information, later used for indexing.

|  |  |
| :---- | :---- |
| Assessment Stage | Incomplete |
| Software | [cadence](http://github.com/cadence-workflow/cadence), [cadence-java-client](https://github.com/cadence-workflow/cadence-java-client), [cadence-python-client](https://github.com/cadence-workflow/cadence-python-client), [cadence-go-client](https://github.com/cadence-workflow/cadence-go-client), [starlark-worker](https://github.com/cadence-workflow/starlark-worker)   |
| Security Provider | No, the primary function of cadence is not security.  |
| Languages | Go, with clients in go, java, python, and starlark.  |
| SBOM | Cadence and its clients do not ship with an SBOM. Generation of an SBOM with clients is  |

#### Security links

Provide the list of links to existing security documentation for the project. You may use the table below as an example:

| Doc | url |
| :---- | :---- |
| Security file | [Security Policy](https://github.com/cadence-workflow/cadence/security/policy), used by default in all Cadence repositories. |
| Default and optional configs | [TLS & mTLS](https://cadenceworkflow.io/docs/concepts/mutual-tls/#implementing-mtls-in-cadence)  [Identity with Cadence](https://cadenceworkflow.io/docs/tech-review/day-0-planning/design/iam/#who-talks-to-cadence-and-how-they-identify)  |

### Overview 

Cadence is a Workflow Orchestration framework where Workflows are defined as standard code. This makes writing workflows simple while providing incredible flexibility. Combined with Cadence’s scalability, reliability, multi-tenancy, and efficiency, Cadence is a popular choice for anything requiring fault-tolerance or scheduling. Common use-cases range from simple cron jobs to infrastructure, CI/CD, batch operations, payment processing, data/ML pipelines, and AI agents.

#### Background

Distributed systems often need to perform a series of actions over a potentially long period of time in a fault tolerant way. As any host could fail at any time, this requires introducing durable storage to track progress and a scheduler to identify what must be resumed.

Workflow Orchestration systems simplify this process by modeling these actions as a Workflow, defining them as a series of tasks. They provide a generic storage solution suitable for any Workflow and an efficient scheduler. Users are able to focus on the specific set of actions that they need to perform rather than storage or scheduling.

With Cadence, users define Workflows as standard code using the Cadence SDK. They deploy their code as part of a worker service, polling the Cadence server for tasks to execute and calling back with the result. Cadence itself is stateless, storing Workflow state in a configurable persistence backend (Cassandra, MySQL, PostgreSQL, etc.).

#### Actors

There are four primary actors:

* **Clients:** Anything that interacts with Cadence, such as:  
  * Workers: Responsible for executing Workflows and their tasks using the Cadence SDK.  
  * Initiators: Services that start or interact with Workflows  
  * Operators: The Cadence UI on behalf of users, or the Cadence CLI  
  * Other Cadence Clusters: Replication is pull-based, so another cluster may be fetching state  
* **Cadence Frontend**: Application proxy that clients interact with  
* **Cadence Internal:** Backing microservices (History, Matching, Worker)  
* **Persistence:** The backing durable storage (Cassandra, MySQL, PostgreSQL, etc.)

Each of these actors are distinct groups of applications that interact via network calls.

Clients interact strictly with Cadence Frontend, which enforces authorization/authentication, rate limiting, and correctness, then performing actions on cadence internal services to complete the request.

#### Actions

Cadence’s actions are networking calls between two actors, typically resulting in subsequent actions. 

* Read Requests (From Clients to Cadence Frontend)  
  * Requests that observe the state of the system  
  * Examples:  
    * Getting the result of a Workflow  
    * Listing all workflows that match a query  
* Write Requests (From Clients to Cadence Frontend)  
  * Requests that mutate workflows  
  * Examples:  
    * Starting a Workflow  
    * Terminating a Workflow  
* Processing (From Clients to Cadence Frontend)  
  * Requests used by the Cadence SDK to execute a Workflow and its Activities  
  * Examples:  
    * Reporting what tasks should be executed next  
    * Reporting the result of an individual task  
* Admin Operations (From Clients to Cadence Frontend)  
  * Clients \-\> Cadence Frontend  
  * Requests used by operators through the UI or CLI to manipulate Workflows or the cluster itself  
  * Examples:  
    * Deleting a Workflow from the database  
    * Changing a configuration value  
* Internal Processing (From Cadence Frontend, Cadence Internal to Cadence Internal)  
  * Requests from one Cadence host to another to carry out the work of a Workflow. Driven either by a request to Frontend or by Cadence’s scheduler  
  * Examples:  
    * Frontend requesting an internal service start a workflow in response to a client requesting it.  
    * A Cadence host pushing a task to a queue held by another host.  
* Persistence (From Cadence Frontend, Cadence Internal to Persistence)  
  * Requests from Cadence Frontend and Internal services to the backing durable storage solution.  
  * Examples:  
    * Storing the state of a Workflow  
    * Writing data to an internal task queue.

[![Cadence Security Diagram](./images/cadence_security_diagram.png)](./images/cadence_security_diagram.png)

#### Goals

##### General Goals

* **Durable execution**: Cadence delivers fault tolerant at-least-once execution guarantees with high reliability  
* **Multi-tenanted at massive scale:** Cadence provides a multi-tenanted system through domain isolation at massive scale  
* **Developer productivity through code-first workflows**: Cadence provides SDKs that give the flexibility of a programming language with the underlying durability of a high-scale multi-region distributed system.   
* **Cloud native operability and portability**: Cadence is not tied to one single provider and can be deployed locally, on-premise, or in the cloud and integrated with your choice of database, search, monitoring, and logging services. Cadence also supports hybrid deployments across multiple databases or cloud providers. 

##### Security Goals

* **Maintain Security:** Cadence aims to ensure that users can configure cadence with the latest security best practices. To do this, Cadence allows users to configure inter-service traffic with TLS and mTLS, use JWT authentication (or bring their own), and user their own AuthZ services.   
* **Interoperability:** Cadence aims to give users the flexibility to configure their deployments with their own existing security services and stack. 

#### Non-goals

##### General

* Cadence is not a database. It is not intended to store arbitrary, queryable data, nor is it intended to store arbitrarily large blobs. Data size should be limited to protect Cadence’s performance and durability guarantees. 

##### Security Goals

* Cadence does not guarantee compliance with specific regulatory requirements. It is up to users to configure Cadence (e.g via data converters, access control) in a manner that meets their business requirements. 

### Self-assessment use

This self-assessment is created by the cadence team to perform an internal analysis of the project's security. It is not intended to provide a security audit of cadence, or function as an independent assessment or attestation of cadence's security health.  
This document serves to provide cadence users with an initial understanding of cadence's security, where to find existing security documentation, cadence plans for security, and general overview of cadence security practices, both for development of cadence as well as security of cadence.  
This document provides the CNCF TAG-Security with an initial understanding of cadence to assist in a joint-assessment, necessary for projects under incubation. Taken together, this document and the joint-assessment serve as a cornerstone for if and when cadence seeks graduation and is preparing for a security audit.

### Security functions and features

#### Critical 

* **Domain scoping**: Workflow executions, task lists, and Workers  are isolated by their domain. Domains share the cluster's persistence and hosts, so they are a logical boundary, not physical isolation.  
* **Worker poll model**: Cadence Workers poll Frontend for decision and activity tasks and report results and heartbeats. Cadence Frontend never dials into a Cadence Worker, so workers need no inbound listening port.  
* **Application code runs in workers**: Workflow and activity code runs only in Cadence Workers built on the SDKs, never in Frontend or Internal.  
* **Single entry point**: All actors (users, workers, CLI, Cadence Web) reach Cadence only through Frontend, where AuthN & AuthZ are enforced. Internal (History, Matching and the internal Worker service) serves only other Cadence services. 

#### Security Relevant

* **Authorization**: Operators can enable the OAuth authorizer or plug in a custom authorizer in code. They can split permissions per domain between groups of users and workers, so each group gets only the access it needs. The default no-op authorizer allows every request.   
* **Authentication**: Clients authenticate with JWTs, which the OAuth authorizer verifies against an internal key pair or an external identity provider. The CLI, the SDKs and Cadence Web can attach the caller's JWT to each request. Cadence signs its own JWTs for system and cross-cluster calls.  
* **Transport security**: Operators can enable TLS and mTLS through configuration for workers connecting to Cadence Frontend, between Cadence Internal (e.g history to matching), between clusters, and on connections to persistence and visibility stores. Encryption must be configured independently for each path.   
* **Client-side payload encryption**: The SDKs' default data converters write payloads in readable, unencrypted encodings: JSON or Thrift. Client SDK lets applications supply a data converter that encrypts inputs, results, signals and query responses before they leave the worker.  
* **Workflow traceability**: Workflow history records the identity that workers report on each decision and activity task, and that users report when they start, signal, cancel or terminate a workflow.  
* **Rate limiter:** Cadence server provides per-domain, per-task-list and per-workflow-ID rate limits. They control incoming traffic from workers and users, which keeps the cluster availability and reduces noisy-neighbor problems in multi-tenant clusters.  
* **Multi-tenant task processing**: Server gives each domain its own weighted round-robin queue for its tasks, so a busy domain cannot starve the others. Operators can set each domain's weight and turn on a per-domain task rate limit.

### Project compliance

Cadence does not document meeting any specific compliance standards. 

### Secure development practices

#### Development Pipeline

All source code is maintained publicly in GitHub across multiple repositories \- one for the [core cadence product](http://github.com/cadence-workflow/cadence), one for [type definitions](https://github.com/cadence-workflow/cadence-idl), and one for each provided cadence SDK. When contributing to cadence users are required to follow our common [pull request conventions](https://cadenceworkflow.io/community/how-to-contribute/pull-request-conventions/) and the [contributing.md](http://contributing.md) file for that repository. 

Changes are first tested locally via unit and integration tests. Once pushed to github the unit tests, automated integration tests, and checks are run on each PR:

* DCO ensures that all commits are signed by the contributor (either via a GPG key or manually signing)  
* Snyk validates that there are no license or security issues introduced by new packages   
* Custom Workflows:  
  * Restrict Workflow Changes ensures that non-maintainers do not update CI without maintainer approval   
  * Fresh Go Deps Check ensures that packages released within the last 14 days cannot be merged  
* Simulation tests ensure that the functionality of the system does not degrade between commits

The core cadence system and all its clients are released manually by tagging a commit on the primary branch and following the standard release process for each language. 

#### Communication Channels

##### Internal 

Cadence maintainers have a weekly zoom meeting on Mondays, communicate via the CNCF slack in \#cadence-maintainers, and communicate in private team slack groups. 

##### Inbound

Contributors to cadence can open issues on GitHub, send a message in the \#cadence-contributors or \#cadence-users channels in the [CNCF slack](https://inviter.co/cncf), or contact the team via email at [cncf-cadence-maintainers@lists.cncf.io](mailto:cncf-cadence-maintainers@lists.cncf.io). Discussions can be [started on GitHub](https://github.com/cadence-workflow/cadence/discussions), on Reddit, or X.

##### Outbound

The cadence team posts new features and releases on the [cadence blog](https://cadenceworkflow.io/blog/), via the [/cadenceworkflow LinkedIn](https://www.linkedin.com/company/cadenceworkflow/), in the CNCF slack in \#cadence-users, and via the distribution group [cncf-cadence-community](https://lists.cncf.io/g/cncf-cadence-maintainers), and from [@cadenceworkflow](https://x.com/cadenceworkflow) on X. Content is also posted to [@cadence-workflow](https://www.youtube.com/@cadence-workflow) on YouTube. 

#### Ecosystem

The cloud native ecosystem is dominated by stateless microservice deployments on kubernetes. However there are a large number of use-cases that extend beyond a single request-reply, require tracking of complex state, respond to asynchronous events, and communicate with external (or internal) unreliable dependencies. Solving these leaves a lot of development and mental complexity to individual developers as they write their system.  

[Cadence](https://cadenceworkflow.io/docs/get-started/#what-is-cadence) provides a server and SDKs that allow developers to offload the complexity, boilerplate, and plumbing and focus on developing solutions to business problems. It does this by providing a service that guarantees durability, availability, scalability while giving developers the full power of their chosen programming language.

Cadence can be combined with an existing architecture \- augmenting existing services or replacing services as appropriate.   

### Security issue resolution

#### Responsible Disclosures Process

Our default disclosure process is [detailed here](https://github.com/cadence-workflow/cadence/security/policy). To report a vulnerability confidentially:

1. Go to the repository with the identified vulnerability, e.g [https\://github.com/cadence-worfklow](https://github.com/cadence-worfklow)  
2. Select the ‘Security and quality’ tab (or navigate directly to `<repo>/security/advisories`  
3. Click ‘New draft security advisory’  
4. Fill out the form and submit

Submitting the advisory will confidentially submit a security report to the cadence maintainers. Cadence maintainers will then triage the issues, identify the appropriate actions, and communicate with the reporter via the GitHub security advisory or a private repository. 

#### Incident Response

The cadence security team reviews new vulnerability disclosures weekly during the maintainers meeting. When a new disclosure is submitted the team will:

* Identify the correct codeowner(s) to triage the ticket and assign it to them  
* The assignee(s) will triage the vulnerability to determine its validity and the next steps  
* The assignee(s) will communicate with the discloser via GitHub when it is accepted or rejected   
* Once a vulnerability is accepted the remediation will be worked on in a private fork \- either with or without the reporter depending on the vulnerability criticality  
* When the vulnerability is remediated the fix will be merged and disclosed via Cadence’s public channels  
  * Affected releases will be marked as vulnerable in GitHub

### Appendix

#### Known Issues Over Time

As of November 2026, no CVE or GitHub Security Advisory (GHSA) has been published for code written in Cadence. Security reports go privately through GitHub Security Advisories, as described in the project's [security policy](https://cadenceworkflow.io/docs/tech-review/day-0-planning/security/security-hygiene/). Security fixes are backported to releases from the last two years. 

Reported issues over time:

* [Visibility-query panics](https://github.com/cadence-workflow/cadence/pull/2562) (2019): Malformed queries could cause panics; validation fixes and regression tests were merged.  
* [Pinot query injection](https://github.com/cadence-workflow/cadence/pull/8131) (2026): Unescaped filter values could alter query predicates; escaping and regression tests were merged.  
* [ListDomains authorization bypass](https://github.com/cadence-workflow/cadence/issues/7823) (2026): Domain metadata could be enumerated without authorization. 

Sources checked: GitHub security advisories ([Server](https://github.com/cadence-workflow/cadence/security/advisories), [Go SDK](https://github.com/cadence-workflow/cadence-go-client/security/advisories), [Java SDK](https://github.com/cadence-workflow/cadence-java-client/security/advisories), [Python SDK](https://github.com/cadence-workflow/cadence-python-client/security/advisories), [Web](https://github.com/cadence-workflow/cadence-web/security/advisories), [IDL](https://github.com/cadence-workflow/cadence-idl/security/advisories)), GitHub Advisory Database ([1](https://github.com/advisories?query=cadence), [2](https://github.com/advisories?query=ecosystem%3Ago+cadence), [3](https://github.com/advisories?query=ecosystem%3Amaven+com.uber.cadence)), OSV ([1](https://osv.dev/list?q=go.uber.org%2Fcadence&ecosystem=Go), [2](https://osv.dev/list?q=github.com%2Fuber%2Fcadence&ecosystem=Go), [3](https://osv.dev/list?q=com.uber.cadence&ecosystem=Maven), [4](https://osv.dev/list?q=cadence-python-client&ecosystem=PyPI)), [Go Vulnerability Database](https://pkg.go.dev/search?q=cadence&m=vuln), [NVD](https://nvd.nist.gov/vuln/search/results?form_type=Basic&results_type=overview&query=uber+cadence&search_type=all), [CVE.org](https://www.cve.org/CVERecord/SearchResults?query=uber%20cadence), Snyk ([1](https://security.snyk.io/package/golang/go.uber.org%2Fcadence), [2](https://security.snyk.io/package/maven/com.uber.cadence:cadence-client)), deps.dev ([1](https://deps.dev/go/go.uber.org%2Fcadence), [2](https://deps.dev/maven/com.uber.cadence:cadence-client)).

#### [CII Best Practices](https://www.bestpractices.dev/en)

Cadence has achieved a "Passing" status for CII Best Practices as of November 24th. More information can be found [here](https://www.bestpractices.dev/en/projects/11161).

#### Case Studies

##### Uber

Uber uses Cadence for: 

* **Infrastructure**: service & config rollout, CD pipelines, health checks & rollbacks, DB maintenance, bad node detection / replacement, compaction, DB backup / restore, migration orchestration, [security](https://www.uber.com/us/en/blog/adding-determinism-and-safety-to-uber-iam-policy-changes/)...  
* **ML / AI**: Agent orchestration, model training, data pipelines, fare estimation, ...  
* **Finance**: payments, tips, disputes, bank verification, account onboarding, promotions, discounts, partnerships, gifting, billing / invoicing, loyalty points, ...  
* **Product**: earner eligibility, onboarding, periodic document & compliance checks, document processing, vehicle management, inventory / catalog management, image processing, ads, repeat orders, vouchers, spending tracking, [notifications](https://www.uber.com/us/en/blog/open-source-orchestration-tool-cadence-overview/), analytics, trip reports, [customer support](https://www.uber.com/us/en/blog/customer-obsession-ticket-routing-workflow-and-orchestration-engine/) …

##### Cloudera

As Cloudera Data Warehouse (CDW) workloads were adopted at scale in public and private cloud environments, their monolithic, stateful architecture hit a wall. Managing 40-minute provisioning cycles with a single-server executor meant that infrastructure instability often resulted in stalled workloads and inconsistent states. [CDW were able to migrate long-running tasks to a fault tolerant solution using Cadence](https://www.youtube.com/watch?app=desktop&v=OU128AzulIM). Once this was done, CDW had zero downtime during events that would have caused issues previously \- including host level memory leaks and node rescheduling. 

##### NetApp

NetApp uses Cadence as a key component of the Instaclustr platform’s control plane architecture. Their automated maintenance system relies on Cadence to orchestrate and schedule maintenance across tens of thousands of hosts in our managed fleet. By adopting Cadence they have been able to offer both our engineers and customers high-throughput, fault-tolerant execution of critical fleet operations.

##### Doordash

[DoorDash](https://github.com/cadence-workflow/cadence/blob/master/ADOPTERS.md#doordash-inc) uses Cadence across a wide range of product and infrastructure use cases, including ETA, [Fulfillment](https://careersatdoordash.com/blog/building-reliable-workflows-cadence-as-a-fallback-for-event-driven-processing/), Order Management, Storage, Catalog, Photos, Ads and more.

DoorDash needed a system to support [their financial partnership integrations](https://careersatdoordash.com/blog/enabling-faster-financial-partnership-integrations-using-cadence/). It needed to allow the development of complex custom workflows with varying requirements, ensure their execution with high reliability and durability to meet the expected uptime for financial institutions, and do so at a massive scale. Data needed to be referenceable and searchable by specific IDs. By using Cadence, Doordash sped up onboarding of new partners, increased visibility into their workflows, and increased the guarantees they could provide to their users. 

#### Related Projects / Vendor

To understand Cadence better, it is useful to compare it with other notable OSS workflow orchestration technologies like Temporal, Apache Airflow, Conductor OSS, and Dapr Workflow.

* Cadence vs [Temporal](https://temporal.io/):  
  * Cadence is a community-owned CNCF project with open governance that avoids vendor lock-in, offering deep multi-tenancy isolation and [lower costs at massive scale](https://www.instaclustr.com/blog/cadence-vs-temporal-understanding-workflow-orchestration-and-temporal-cloud-pricing/).  
  * Temporal is a commercialized fork of Cadence that offers broader multi-language SDK support, both a self-hosted server and a commercial cloud service.  
* Cadence vs [Apache Airflow](https://airflow.apache.org/):  
  * Cadence is an event-driven orchestration engine built for dynamic, long-running application workflows in Go, Java, or Python, offering low-latency dispatch, native retries, and durable state recovery.  
  * Apache Airflow is a schedule-driven data orchestration platform built around static Python Directed Acyclic Graphs (DAGs), excelling at batch ETL pipelines rather than low-latency, event-driven microservices.  
* Cadence vs [Conductor OSS](https://conductor-oss.org/):  
  * Cadence is a code-first orchestration engine where workflows are written directly as deterministic code in Go or Java, prioritizing strict type safety and complex long-running logic over visual management  
  * Conductor OSS is a configuration-first engine that defines workflows using a language-agnostic JSON DSL or visual UI editor, decoupling workflow orchestration from the underlying tasks and supporting a broader range of worker languages like Python and JavaScript  
* Cadence vs [Dapr Workflow](https://docs.dapr.io/developing-applications/building-blocks/workflow/workflow-overview/):  
  * Cadence is built as a dedicated, horizontally scalable orchestration engine designed for standalone, high-volume workloads across diverse infrastructure.  
  * Dapr Workflow is a lightweight, built-in building block within the broader Dapr sidecar runtime that prioritizes developer simplicity and portability across cloud-native microservices without requiring a separate orchestration server.

The [Cadence documentation](https://cadenceworkflow.io/) provides further details on its architecture, core concepts, and capabilities. For more information, visit the [Cadence Comparison FAQ](https://cadenceworkflow.io/faq/cadence-vs-temporal/).

