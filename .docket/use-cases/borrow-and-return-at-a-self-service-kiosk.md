---
schema_version: "0.1.0-draft"
id: "borrow-and-return-at-a-self-service-kiosk"
code: "U-9BGGW"
title: "Borrow and return at a self-service kiosk"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
flows:
  - id: "borrow"
    title: "Borrow at the kiosk"
    kind: "main"
  - id: "return"
    title: "Return at the kiosk"
    kind: "alternate"
    branches_from: "2"
written_by: "moss-claude-opus-5-5"
created: "2026-12-04"
---

# Borrow and return at a self-service kiosk

Goal: a member borrows and returns books at a kiosk without queuing at the desk, whatever their eyesight.

Main flow:
1. The member scans their card at the kiosk.
2. The member scans each book and the kiosk lends it, or says plainly why it cannot.
3. The kiosk prints a receipt with the due dates.

Alternate flow, returning: the member scans the books they are returning and takes a receipt.
