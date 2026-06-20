# Issue: Cross-Node Pod Networking Broken on CCE Standard Cluster

**Date discovered:** 2026-06-19

## Summary

Several services (Grafana Tempo, Dapr) were crashing with DNS timeouts. After investigation, the root cause is that **cross-node pod communication is entirely broken** on the cluster — not just for those services.

## Root Cause

The cluster uses the `vpc-router` CNI plugin, which is supposed to automatically create VPC static routes so that pods on different nodes can reach each other. Each node gets its own pod subnet:

| Node | Pod CIDR |
|---|---|
| `192.168.0.173` | `10.0.0.0/25` |
| `192.168.0.157` | `10.0.0.128/25` |
| `192.168.0.35` | `10.0.1.0/25` |

For pods on one node to reach pods on another, the Huawei Cloud VPC route table needs entries routing each pod CIDR to its respective node. These routes are created automatically by the CNI via a Kubernetes secret called `canal-secret` (which holds the VPC API credentials). **That secret is missing from the cluster**, so no VPC routes were ever created and the VPC route table is empty.

As a result, any traffic between pods on different nodes is silently dropped. DNS fails for pods on node `192.168.0.35` because both CoreDNS replicas happen to run on the other two nodes, making DNS completely unreachable for any pod scheduled there.

Services that appeared to work (like Loki) only did so because their pods were accidentally co-scheduled on the same node, avoiding the cross-node problem entirely.

## How to Reproduce

1. Schedule a pod with `hostNetwork: true` on any node
2. Try to ping a pod IP on a different node — 100% packet loss
3. Check VPC route table for the cluster VPC: it is empty

## Fix

**Option A (permanent):** Provision `canal-secret` in the `kube-system` namespace with valid VPC API credentials so the CNI can self-manage routes going forward. Check with the CCE product team on the expected secret format.

**Option B (manual workaround):** Add the following three static routes to the VPC route table in the Huawei Cloud console (VPC → Route Tables → Default route table), with next hop type "ECS" pointing to the respective node instance:

| Destination | Next Hop |
|---|---|
| `10.0.0.0/25` | `192.168.0.173` |
| `10.0.0.128/25` | `192.168.0.157` |
| `10.0.1.0/25` | `192.168.0.35` |

## Notes

- This is a cluster provisioning gap — the CNI credentials were never injected
- Node health checks do NOT surface this: all nodes show `NetworkUnavailable: False` and `Ready: True`
- `kube-proxy` is running and iptables rules are correct; the problem is purely at the VPC routing layer
- After adding the routes, Tempo and Dapr can be reinstalled via `scripts/install/install-tempo.sh` and `scripts/install/install-dapr.sh`
