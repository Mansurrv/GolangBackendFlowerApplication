# Incident Postmortem: Order Service outage due to invalid DB config

## Summary
**Incident ID:** INC-ORDER-DB-001  
**Service:** `service-order`  
**Impact:** Order creation and order listing unavailable (HTTP 5xx / timeouts).  
**Customer impact:** Users could not place new orders; existing orders could not be queried reliably.  
**Duration:** ~23 minutes (from detection to full recovery).  

## Timeline (UTC)
- **10:00** — **Detection:** Alert fired (`HighErrorRate`) for `service-order`. On-call received notification.
- **10:02** — **Triage:** Verified elevated 5xx in gateway logs for `/api/orders/`. Confirmed `service-order` pods/containers are restarting.
- **10:05** — **Diagnosis:** Checked `service-order` logs; saw repeated DB connection failures. Confirmed configuration drift: wrong `DB_CONNECTION_STRING` (or `MONGO_URI` equivalent) applied in deployment.
- **10:12** — **Mitigation:** Rolled back config to last known-good value; redeployed `service-order`.
- **10:18** — **Validation:** Health checks returned `ready`; error rate dropped; end-to-end order creation succeeded.
- **10:23** — **Resolution:** Incident closed; began follow-up actions.

## Root Cause
An incorrect database connection string was deployed for `service-order`. The service could not establish a DB connection on startup, leading to repeated restarts and failed requests.

Contributing factors:
- Missing pre-deploy validation of configuration values.
- Lack of “config sanity check” gating (e.g., fail-fast with a clear error before accepting traffic).
- Insufficient separation between environments (staging vs production config).

## Lessons Learned
- Configuration changes are a high-risk change class and require the same rigor as code changes.
- Readiness checks must reflect dependency health to prevent routing traffic to an unhealthy instance.
- Rollback paths should be documented and fast (e.g., `kubectl rollout undo` or Swarm service update rollback).

## Action Items
1. **Add config validation gate** in CI/CD (lint/validate required env vars and URL formats before deploy).  
2. **Introduce staged rollout** (canary or blue/green) for config changes with automatic rollback on SLO breach.  
3. **Improve observability**:
   - Add explicit metrics for DB connection failures.
   - Add structured logs with config version/hash and dependency status.
4. **Improve runbooks**:
   - A “DB connectivity failure” runbook with commands, dashboards, rollback steps.
5. **Secrets management**:
   - Store DB credentials in a secret manager (K8s Secrets / AWS SSM / Vault) and restrict editing rights.

