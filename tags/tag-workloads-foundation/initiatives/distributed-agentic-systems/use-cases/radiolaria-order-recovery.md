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

Which record lets a reader distinguish the attempt that produced an effect from the one that returned its evidence? The kitchen issued one ticket on the first `ACCEPT`, but the reply was lost. A later `RECONCILE` and a duplicate `ACCEPT` both returned that same ticket. In a follow-up check, exchanging intact responses to two requests for the same order preserved both signatures and the receipt. The signed request references exposed the mismatch. For the duplicate, the public record retains the request ID but omits the full request body. The example leaves open how much request evidence an independent observer needs across ownership boundaries.

## References

- [Recorded run, code and reproduction instructions](https://github.com/AAkhtanin/radiolaria-experiments/tree/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars)
- [Service audit and buyer observations](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/lab/evidence/service.json)
- [Same-order response swap](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-attempts.mjs) and [results](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-results.json)
