---
schema_version: "0.1.0-draft"
id: "find-a-book-in-the-catalog"
code: "U-JCR3E"
title: "Find a book in the catalog"
actor: "Member"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Librarian"
flows:
  - id: "title-or-author"
    title: "Search by title or author"
    kind: "main"
  - id: "subject"
    title: "Browse by subject"
    kind: "alternate"
    branches_from: "1"
written_by: "fern-claude-opus-5-5"
created: "2026-12-04"
---

# Find a book in the catalog

Goal: a member finds out whether the library has a book, and where a copy is.

Main flow:
1. The member types a title or an author on the catalog screen or the website.
2. The catalog lists the matching titles.
3. The member opens one and sees each copy, its branch and whether it is on the shelf.

Alternate flow, by subject: the member browses a subject and narrows it down.
