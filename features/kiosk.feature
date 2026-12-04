Feature: Self-service kiosk

  @KSK-01
  Rule: A member can borrow at the kiosk with a card scan

    @wip
    @id-kiosk-borrow-with-card-scan
    Scenario: Borrowing with a card scan
      Given a member scans their card at the kiosk
      When they scan "Dune"
      Then "Dune" is lent to them
      And the kiosk shows its due date

    @wip
    @id-kiosk-refused-at-the-limit-shows-why
    Scenario: The kiosk says why at the limit
      Given a member with 5 books on loan scans their card
      When they scan another book
      Then it is not lent
      And the kiosk says they hold the most they can and how to borrow another

  @KSK-02
  Rule: The kiosk can show large, high-contrast text

    @wip
    @id-kiosk-large-text-stays-for-the-session
    Scenario: Large text stays for the session
      Given a member turns on large text at the kiosk
      When they borrow a book
      Then the text stays large until they finish
      And the next member starts with the usual text

  @KSK-03
  Rule: A member can return at the kiosk

    @wip
    @id-kiosk-return-prints-a-receipt
    Scenario: Returning at the kiosk prints a receipt
      Given a member has "Dune" on loan
      When they scan it at the kiosk's return slot
      Then the loan is closed
      And the kiosk prints a receipt naming "Dune"
