# Use case: Radiolaria order recovery

- Project or team: [Radiolaria](https://github.com/AAkhtanin/radiolaria-experiments/tree/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars)
- Contact: @AAkhtanin
- Status: running in test
- Last updated: 2026-12-12

## What it does

A buyer orders two pizzas. The training bank records a debit and the kitchen issues a ticket, but neither reply reaches the buyer. In one local test with five role processes and one Kubernetes cluster, the buyer recovered both original receipts without creating a second debit or ticket.

## Architecture

Radiolaria Green 21.3-r05 ran a directory, buyer, seller, bank and kitchen on an Apple silicon host. The directory located the offer. The buyer held the unfinished order. The bank owned payment state. The seller and kitchen shared an owner and used distinct keys. The kitchen owned ticket issuance.

A single-node kind cluster ran a Python HTTP lookup handler and the Azure KARS v0.1.28 controller. After the bank receipt was recovered, the handler was unavailable. A host bridge kept the run ID, order ID and bank receipt digest. The handler could return a reconciliation command. It held no ledger or owner key.

## Streams it touches

- [x] Protocol and communication interoperability: a signed reply identifies its request and carries the original signed receipt.
- [x] Gateway and data plane: the bridge checks a fresh nonce, the replacement Pod UID and the queued job on the HTTP path.
- [x] Runtime and container abstraction: Kubernetes replaces the handler while the host keeps the buyer process alive.
- [x] State, memory and persistence: the buyer retains the open order and each owner retains its committed result.
- [x] Governance, observability, security and policy: API audit records identify the quota change. Separate owner records identify the debit and ticket.

## Standards and patterns exercised

Kubernetes Deployments, ResourceQuota, RBAC and audit metadata supported the recovery path. Application messages used a project-specific protocol with Ed25519 signatures. One lab operator scripted the proposer and approver identities. This exercise covered a failure path of the [shared scenario](../stream-plans/README.md). It used no model inference, MCP, A2A or independent human approver.

## Decisions and why

The driver requested one replica under a zero-Pod quota. After approval, KARS removed the quota and Kubernetes created a Pod. The new handler answered a probe at 10:22:07.280 UTC. The buyer still had no kitchen receipt a millisecond later. The bridge admitted a lookup for the original order because issuing a fresh order could repeat an effect.

The restarted kitchen signed a new reply containing the original receipt. The buyer accepted it at 10:22:08.885. A subsequent history read left both ledgers unchanged. In separate checks on copies, a missing receipt and a valid receipt for another same-price order both left this order unresolved.

## Gaps

Which record lets a reader distinguish the attempt that produced an effect from the one that returned its evidence? In a follow-up check, exchanging intact responses to two requests for the same order preserved both signatures and the receipt. The signed request references exposed the mismatch. The public records retain only the ID for one of those requests. The example leaves open how much request evidence an independent observer needs across ownership boundaries.

## References

- [Recorded run, code and reproduction instructions](https://github.com/AAkhtanin/radiolaria-experiments/tree/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars)
- [Service audit and buyer observations](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/lab/evidence/service.json)
- [Same-order response swap](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-attempts.mjs) and [results](https://github.com/AAkhtanin/radiolaria-experiments/blob/e31f1923977d269352350e1783693f88dae07f4b/experiments/order-recovery-kars/swap-results.json)
