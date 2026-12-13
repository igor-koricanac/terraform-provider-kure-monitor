---
page_title: "kure_monitor_user Data Source - kure-monitor"
subcategory: ""
description: |-
  Look up an existing Kure Monitor user by email or username.
---

# kure_monitor_user (Data Source)

Look up an existing Kure Monitor user by `email` or `username`.

## Example Usage

```hcl
data "kure_monitor_user" "alice" {
  email = "alice@company.com"
}
```

## Schema

### Optional

- `email` (String) Email address of the user.
- `username` (String) Username of the user.

### Read-Only

- `id` (Number) Numeric ID of the user.
- `role` (String) Platform role (`member` or `admin`).
