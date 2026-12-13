---
page_title: "kure_monitor_user Resource - kure-monitor"
subcategory: ""
description: |-
  Manages a local Kure Monitor user account.
---

# kure_monitor_user (Resource)

Manages a local Kure Monitor user account.

## Example Usage

```hcl
resource "kure_monitor_user" "alice" {
  username = "alice"
  email    = "alice@company.com"
  password = var.alice_initial_password
  role     = "member"
}
```

## Schema

### Required

- `username` (String) Unique username (3–64 characters).
- `email` (String) Unique email address of the user.
- `password` (String, Sensitive) Initial password (at least 8 characters).

### Optional

- `role` (String) Platform role: `member` or `admin`. Defaults to `member`.

### Read-Only

- `id` (Number) Numeric ID of the user.

## Import

```bash
terraform import kure_monitor_user.alice 2
```
