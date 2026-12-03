Feature: Returns

  @RET-01
  Rule: A returned book closes its loan

    @wip
    @id-returns-returning-a-book-closes-the-loan
    Scenario: Returning a book closes its loan
      Given a member has "The Hobbit" on loan
      When the librarian scans "The Hobbit" at the returns desk
      Then the member has no books on loan
      And "The Hobbit" is on the shelf

  @RET-02
  Rule: A late return shows its fine

    @wip
    @id-returns-a-late-return-shows-the-fine
    Scenario: A late return shows its fine
      Given a member has a book 4 days overdue
      When the librarian scans it at the returns desk
      Then a fine of $1.00 is shown, at 25 cents a day
