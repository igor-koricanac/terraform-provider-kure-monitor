---
page_title: "kure_monitor_team_membership Resource - kure-monitor"
subcategory: ""
description: |-
  Authoritatively manages the members of a Kure Monitor team using emails or usernames.
---

# kure_monitor_team_membership (Resource)

Authoritatively manages the members of a Kure Monitor team. Pass user **emails** (case-insensitive) or **usernames** directly — no `data` blocks required.

## Example Usage

```hcl
resource "kure_monitor_team_membership" "payments_members" {
  team_id = kure_monitor_team.payments.id
  members = [
    "alice@company.com",
    "bob@company.com",
    "charlie",
  ]
}
```

## Schema

### Required

- `team_id` (Number) ID of the team (`kure_monitor_team.example.id`).
- `members` (Set of String) Set of user emails (case-insensitive) or usernames to assign to the team.

## Import

```bash
terraform import kure_monitor_team_membership.payments_members 1
```
