---
page_title: "kure_monitor_team Data Source - kure-monitor"
subcategory: ""
description: |-
  Look up an existing Kure Monitor team by name.
---

# kure_monitor_team (Data Source)

Look up an existing Kure Monitor team by `name`.

## Example Usage

```hcl
data "kure_monitor_team" "payments" {
  name = "payments-team"
}
```

## Schema

### Required

- `name` (String) Name of the team.

### Read-Only

- `id` (Number) Numeric ID of the team.
- `description` (String) Description of the team.
- `access_level` (String) Permission level (`read` or `write`).
- `all_namespaces` (Boolean) Whether the team has access to all namespaces.
- `namespaces` (Set of String) Accessible namespaces.
- `tabs` (Set of String) Visible UI tabs.
