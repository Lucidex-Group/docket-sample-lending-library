---
schema_version: "0.1.0-draft"
id: "collect-a-held-book"
code: "U-9FHGC"
title: "Collect a held book"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "pick-up"
    title: "Pick up from the hold shelf"
    kind: "main"
  - id: "expires"
    title: "A hold runs out"
    kind: "alternate"
    branches_from: "3"
written_by: "moss-claude-opus-5-5"
created: "2026-12-04"
---

# Collect a held book

Goal: a member who reserved a book picks it up while it is held for them.

Main flow:
1. A returned book that a member reserved goes on the hold shelf with their name.
2. The member is told it is waiting.
3. The member collects it within seven days and it becomes a loan.

Alternate flow, the hold runs out: an uncollected book goes to the next member in the queue, or back on the shelf.
