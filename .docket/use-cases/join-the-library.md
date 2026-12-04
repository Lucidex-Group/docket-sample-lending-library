---
schema_version: "0.1.0-draft"
id: "join-the-library"
code: "U-E9C9Q"
title: "Join the library"
actor: "Visitor"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "at-the-desk"
    title: "Join at the desk"
    kind: "main"
  - id: "lost-card"
    title: "Replace a lost card"
    kind: "alternate"
    branches_from: "1"
  - id: "online"
    title: "Join online before visiting"
    kind: "alternate"
    branches_from: "1"
written_by: "fern-claude-opus-5-5"
created: "2026-12-04"
---

# Join the library

Goal: a visitor becomes a member and leaves with a card they can borrow with straight away.

Main flow:
1. The visitor asks to join at the desk.
2. The librarian checks a proof of address.
3. The library issues a card with a new number.

Alternate flow, a lost card: the member reports the card lost; it is barred at once and a new one is issued.

Alternate flow, joining online: the visitor fills in the form before visiting, and the card is issued once the desk has seen their proof of address.
