---
schema_version: "0.1.0-draft"
id: "keep-a-book-longer"
code: "U-U5AHT"
title: "Keep a book longer"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
flows:
  - id: "renew"
    title: "Renew a loan"
    kind: "main"
  - id: "reminder"
    title: "Be reminded before a loan is due"
    kind: "alternate"
    branches_from: "1"
written_by: "wren-claude-opus-5-5"
created: "2026-12-03"
---

# Keep a book longer

Goal: a member who has not finished a book keeps it for another three weeks, without coming to the desk.

Main flow:
1. The member asks to renew a loan, from the self-service screen or from a reminder.
2. The library checks that no one else is waiting for the book.
3. The loan is renewed and the new due date is shown.

Alternate flow, a reminder: two days before a loan is due, the library sends the member a message naming the book, with a way to renew it.
