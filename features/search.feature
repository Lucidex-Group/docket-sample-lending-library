Feature: Catalog search

  @SRC-01
  Rule: A member finds a book by its title or its author

    @id-search-finds-a-title
    Scenario: Finding a book by its title
      Given the catalog holds "The Hobbit"
      When a member searches for "hobbit"
      Then "The Hobbit" is listed

    @id-search-finds-an-author
    Scenario: Finding every book by an author
      Given the catalog holds "Dune" and "Dune Messiah" by Frank Herbert
      When a member searches for "Herbert"
      Then both books are listed

    @wip
    @id-search-ignores-accents
    Scenario: Finding an author whose name has an accent
      Given the catalog holds "Jane Eyre" by Charlotte Brontë
      When a member searches for "Bronte"
      Then "Jane Eyre" is listed

  @SRC-02
  Rule: A member can browse a subject

    @wip
    @id-search-browse-a-subject
    Scenario: Browsing a subject
      Given the catalog holds books on "Gardening"
      When a member opens the subject "Gardening"
      Then the books on it are listed, newest first

  @SRC-03
  Rule: A result shows where each copy is

    @wip
    @id-search-shows-copies-by-branch
    Scenario: Seeing which branch has a copy
      Given "Dune" has a copy at Central on the shelf and one at Eastside on loan
      When a member opens "Dune" in the catalog
      Then they see the Central copy on the shelf
      And the Eastside copy due back on its due date
