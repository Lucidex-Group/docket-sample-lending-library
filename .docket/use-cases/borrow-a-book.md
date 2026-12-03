---
schema_version: "0.1.0-draft"
id: "borrow-a-book"
code: "U-YZYGE"
title: "Borrow a book"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "at-the-desk"
    title: "Borrow at the desk"
    kind: "main"
  - id: "reserve"
    title: "Reserve a book that is out"
    kind: "alternate"
    branches_from: "1"
written_by: "wren-claude-opus-5-5"
created: "2026-12-03"
---

# Borrow a book

Goal: a member leaves with a book and the library knows who has it and when it is due.

Main flow:
1. The member brings a book to the desk, or to the self-service screen.
2. The librarian scans the member card and the book.
3. The library records the loan and prints the due date, three weeks on.

Alternate flow, the book is out: the member reserves it and is told when it comes back.
