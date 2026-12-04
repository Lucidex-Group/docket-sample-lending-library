Feature: The hold shelf

  @HLD-01
  Rule: A held book waits seven days for its member

    @wip
    @id-holds-held-book-waits-seven-days
    Scenario: A held book waits seven days
      Given "Dune" comes back and a member reserved it
      When it goes on the hold shelf
      Then it is held for that member for seven days

    @wip
    @id-holds-picked-up-hold-becomes-a-loan
    Scenario: A collected hold becomes a loan
      Given "Dune" is on the hold shelf for a member
      When that member collects it
      Then it is lent to them
      And no one else can collect it

  @HLD-02
  Rule: An uncollected hold passes on

    @wip
    @id-holds-expired-hold-passes-to-the-next-member
    Scenario: An expired hold passes to the next member
      Given "Dune" has been on the hold shelf for seven days
      And another member is waiting for it
      When the hold runs out
      Then it is held for the next member
      And they are told it is waiting
