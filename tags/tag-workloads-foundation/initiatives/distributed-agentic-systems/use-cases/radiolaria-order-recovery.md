# Use case: Radiolaria order recovery

- Project or team: [Radiolaria](https://github.com/AAkhtanin/radiolaria-experiments/tree/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars)
- Contact: @AAkhtanin
- Status: running in test
- Last updated: 2026-12-15

## What it does

A buyer orders two pizzas. The training bank records a debit and the kitchen issues a ticket, but neither reply reaches the buyer. In one local test with five role processes and one Kubernetes cluster, the buyer recovered both original receipts without creating a second debit or ticket.

## Architecture

Andrii Akhtanin (@AAkhtanin) ran this test on one Apple silicon Mac. Green 21.3-r05 ran five processes on the host. The directory located the seller’s offer. The buyer held the unfinished order. The bank recorded the payment and the kitchen issued the ticket. The seller and kitchen shared an owner and used distinct keys.

A single-node kind cluster ran a Python HTTP lookup handler and the SRE controller from [Microsoft’s Agent Reference Stack for Kubernetes (KARS v0.1.28)](https://github.com/Azure/kars/releases/tag/v0.1.28). After the bank receipt was recovered, the handler was unavailable. A host bridge kept the run ID, order ID and bank receipt digest. The handler held no ledger or owner key.

## Streams it touches

- [x] Protocol and communication interoperability: a signed reply identifies its request and carries the original signed receipt.
- [x] Gateway and data plane: the bridge checks a fresh nonce, the replacement Pod UID and the queued job on the HTTP path.
- [x] Runtime and container abstraction: Kubernetes replaces the handler while the host keeps the buyer process alive.
- [x] State, memory and persistence: the buyer retains the open order and each owner retains its committed result.
- [x] Governance, observability, security and policy: API audit records identify the quota change. Separate owner records identify the debit and ticket.

## Standards and patterns exercised

Kubernetes Deployments, ResourceQuota, RBAC and audit metadata supported the recovery path. Application messages used a project-specific protocol with Ed25519 signatures. The test driver confirmed the purchase, requested reconciliation and scripted both the proposal and approval of the KARS action. The roles followed deterministic rules. This run used no model inference, MCP, A2A or independent human approver.

## Decisions and why

The test held the buyer’s decision fixed to examine [who can resolve an uncertain outcome](../stream-plans/EXAMPLE-state-memory.md#L74). In a [separate run on the same Green build](https://github.com/AAkhtanin/radiolaria-radik/blob/9612f3a02ddf6bdffc51a33bb940a77b365d2ae2/docs/public/evidence/green-field-and-live/README.md#L18-L42), model agents helped the seller price the menu and the buyer choose a basket. The pizzeria owner signed the menu and the customer confirmed the basket.

In the recovery test, the driver requested one replica under a zero-Pod quota. After scripted approval, KARS removed the quota and Kubernetes replaced the lookup Pod. At 10:22:07.280 UTC the driver received the new Pod’s response to an HTTP probe. The buyer already had proof of payment. One millisecond after the probe response, the buyer still had no kitchen receipt. Green marked the order `reconcile_only` and set `new_intent_allowed` to `false`. The replacement handler could return a lookup command. Only the kitchen could supply the missing ticket.

Green restarted the kitchen separately on the Mac. The new process signed a reply with a new key and returned the original signed ticket. The buyer accepted the ticket at 10:22:08.885 UTC. A subsequent history read left both ledgers unchanged. In separate checks on copies, a missing receipt and a valid receipt for another same-price order both left this order unresolved.

## Gaps

Which record distinguishes the call that produced an effect from the calls that returned its evidence?

The kitchen issued a ticket on the first `ACCEPT`. Its reply never reached the buyer. When the replacement Pod answered the probe, the buyer had proof of payment and still needed the kitchen’s receipt ([draft §7.3, Authority and observation](https://github.com/cncf/toc/blob/73a45ca7cf65642d140c607458addf3e2f910f50/tags/tag-workloads-foundation/initiatives/distributed-agentic-systems/07_Reference_Architecture.md#L67)).

A later `RECONCILE` and a duplicate `ACCEPT` both returned that ticket. After a swap, both reply signatures still verified. Neither signed `request_ref` matched its new request ID. For these two `ACCEPT` calls, Green’s export includes the request IDs and hashes but omits the request bodies.

A separate [runnable example with synthetic records](https://github.com/probityai/agent-evidence-vectors/blob/dfa988fe093330a1105edb8ed443b0d02cb3cfbd/corpora/vectors-claim-evidence/README.md#L22-L32) illustrates [R1 and R3 in draft §6a](https://github.com/cncf/toc/blob/71fa55d194842e444d05b1a64623790b966e437a/tags/tag-workloads-foundation/initiatives/distributed-agentic-systems/06_Governance_Observability_Security_and_Policy.md#L18-L20). Even with the replies crossed, a reader can match the request digest in the owner’s signed commit to the first submission. Without that submission, the receipt still verifies and the link to the original request remains incomplete.

What must each party retain so an independent reviewer can check both links?

## References

- [Recorded run, code and reproduction instructions](https://github.com/AAkhtanin/radiolaria-experiments/tree/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars)
- [Service audit and buyer observations](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/lab/evidence/service.json)
- [Same-order response swap](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-attempts.mjs) and [results](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-results.json)
