---
page_title: "kure_monitor_team Resource - kure-monitor"
subcategory: ""
description: |-
  Manages a Kure Monitor RBAC team.
---

# kure_monitor_team (Resource)

Manages a Kure Monitor RBAC team, including its namespace scope, access level (`read` or `write`), and visible UI tabs.

## Example Usage

```hcl
resource "kure_monitor_team" "payments" {
  name           = "payments-team"
  description    = "Payments microservices"
  access_level   = "write"
  all_namespaces = false
  namespaces     = ["payments-prod", "payments-staging"]
  tabs           = ["pod_monitoring", "security_scanner", "diagram", "ai_advice"]
}
```

## Schema

### Required

- `name` (String) Unique name of the team.

### Optional

- `access_level` (String) Permission level: `read` or `write`. Defaults to `read`.
- `all_namespaces` (Boolean) When `true`, grants access to all Kubernetes namespaces. Defaults to `false`.
- `description` (String) Optional description of the team.
- `namespaces` (Set of String) Kubernetes namespaces accessible by the team.
- `tabs` (Set of String) UI tabs visible to the team (`pod_monitoring`, `security_scanner`, `diagram`, `ai_advice`).

### Read-Only

- `id` (Number) Numeric ID of the team.

## Import

```bash
terraform import kure_monitor_team.payments 1
```
