# Terraform Provider for Kure Monitor

Official Terraform provider for managing [Kure Monitor](https://github.com/igor-koricanac/kure-monitor) RBAC (teams, team memberships, and users).

## Quick Start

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
  endpoint = "https://kure.example.com"
  token    = var.kure_monitor_token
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

## Publishing to the Terraform Registry

1. Generate a GPG key pair (`gpg --full-generate-key`).
2. Add the **public** GPG key to your account on [registry.terraform.io](https://registry.terraform.io).
3. Add `GPG_PRIVATE_KEY` and `PASSPHRASE` as GitHub Actions secrets in this repository.
4. Push a tag (e.g. `git tag v0.1.0 && git push origin v0.1.0`) — GitHub Actions + GoReleaser will build, sign, and publish the release automatically.
5. In [registry.terraform.io](https://registry.terraform.io), click **Publish → Provider** and select `igor-koricanac/terraform-provider-kure-monitor`.
