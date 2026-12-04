---
schema_version: "0.1.0-draft"
id: "move-a-book-between-branches"
code: "U-6Y8FU"
title: "Move a book between branches"
actor: "Librarian"
lifecycle: "proposed"
origin: "stated"
supporting_actors:
  - "Van driver"
flows:
  - id: "send"
    title: "Send a book to another branch"
    kind: "main"
  - id: "member-asks"
    title: "A member asks for a copy from another branch"
    kind: "alternate"
    branches_from: "1"
written_by: "moss-claude-opus-5-5"
created: "2026-12-04"
---

# Move a book between branches

Goal: a book reaches the branch where a member wants it, and the library knows where it is on the way.

Main flow:
1. A librarian marks a book to go to another branch.
2. The book goes on the next van and is shown as in transit.
3. The receiving branch scans it in and it goes on their shelf.

Alternate flow, a member asks: a member asks for a copy held at another branch to be sent to theirs.
