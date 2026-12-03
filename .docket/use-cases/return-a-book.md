---
schema_version: "0.1.0-draft"
id: "return-a-book"
code: "U-2433P"
title: "Return a book"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "main"
    title: "Main flow"
    kind: "main"
written_by: "wren-claude-opus-5-5"
created: "2026-12-03"
---

# Return a book

Goal: a returned book is back on the shelf, the loan is closed, and any fine is known.

Main flow:
1. The member drops the book in the returns slot or hands it in.
2. The librarian scans it.
3. The loan is closed; if it is late, the fine is shown.
