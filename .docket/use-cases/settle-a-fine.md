---
schema_version: "0.1.0-draft"
id: "settle-a-fine"
code: "U-36KQS"
title: "Settle a fine"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "pay"
    title: "Pay a fine"
    kind: "main"
  - id: "waive"
    title: "Waive a fine"
    kind: "alternate"
    branches_from: "1"
written_by: "fern-claude-opus-5-5"
created: "2026-12-04"
---

# Settle a fine

Goal: a fine is paid or waived, and the member's balance is right.

Main flow:
1. The member asks to pay a fine at the desk or the kiosk.
2. The library takes the payment and clears the balance.

Alternate flow, waived: a librarian waives a fine and records why.
