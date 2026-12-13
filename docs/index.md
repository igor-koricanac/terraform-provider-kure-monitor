---
page_title: "kure-monitor Provider"
subcategory: ""
description: |-
  Manage Kure Monitor RBAC (teams, team memberships, and users) via Terraform.
---

# Kure Monitor Provider

Use the **Kure Monitor** provider to manage RBAC (teams, namespace scopes, visible tabs, team memberships, and local users) in [Kure Monitor](https://github.com/igor-koricanac/kure-monitor).

## Example Usage

```hcl
terraform {
  required_providers {
    kure = {
      source  = "igor-koricanac/kure-monitor"
      version = "~> 0.1"
    }
  }
}

provider "kure" {
  endpoint = "https://kure.example.com" # or KURE_MONITOR_ENDPOINT
  token    = var.kure_monitor_token     # or KURE_MONITOR_TOKEN
}

resource "kure_monitor_team" "payments" {
  name           = "payments-team"
  description    = "Payments microservices"
  access_level   = "write"
  all_namespaces = false
  namespaces     = ["payments-prod", "payments-staging"]
  tabs           = ["pod_monitoring", "security_scanner", "diagram", "ai_advice"]
}

resource "kure_monitor_team_membership" "payments_members" {
  team_id = kure_monitor_team.payments.id
  members = [
    "alice@company.com",
    "bob@company.com",
  ]
}
```

## Schema

### Optional

- `endpoint` (String) Base URL of the Kure Monitor API. Can also be set via `KURE_MONITOR_ENDPOINT`.
- `token` (String, Sensitive) Admin bearer token (`KURE_SERVICE_TOKEN`). Can also be set via `KURE_MONITOR_TOKEN`.
- `insecure` (Boolean) Skip TLS certificate verification. Can also be set via `KURE_MONITOR_INSECURE`.
