Feature: Borrowing

  @BRW-01
  Rule: A member can borrow a book that is on the shelf

    @id-borrowing-a-book-on-the-shelf
    Scenario: Borrowing a book that is on the shelf
      Given a member with no books on loan
      And "The Hobbit" is on the shelf
      When the librarian lends "The Hobbit" to the member
      Then the member has 1 book on loan
      And the due date is 21 days from today

    @id-borrowing-refused-at-the-limit
    Scenario: Borrowing is refused at five books
      Given a member with 5 books on loan
      When the librarian tries to lend them another book
      Then the loan is refused
      And the librarian is told the member is at the limit of five

    @wip
    @id-borrowing-receipt-shows-the-local-due-date
    Scenario: The receipt shows the due date as the library's own day
      Given it is 7:45 pm at the library
      When a member borrows "Dune"
      Then the receipt says it is due back on the day three weeks on

  @BRW-02
  Rule: A member can reserve a book that is out on loan

    @wip
    @id-borrowing-reserving-a-book-out-on-loan
    Scenario: Reserving a book that is out on loan
      Given "Dune" is out on loan
      When a member reserves "Dune"
      Then the member is first in the queue for "Dune"
      And they are sent a message when it is returned
