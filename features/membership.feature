Feature: Membership

  @MEM-01
  Rule: A visitor who proves their address gets a card

    @wip
    @id-membership-new-member-gets-a-card
    Scenario: A new member gets a card
      Given a visitor shows a proof of address at the desk
      When the librarian issues them a card
      Then they have a card with a new number
      And the card can be found by its number

    @wip
    @id-membership-refused-without-proof-of-address
    Scenario: No card without a proof of address
      Given a visitor has no proof of address with them
      When the librarian tries to issue a card
      Then no card is issued
      And the librarian is told a card needs proof of address

  @MEM-02
  Rule: A lost card is barred and replaced

    @wip
    @id-membership-lost-card-is-barred
    Scenario: A lost card is barred
      Given a member reports their card lost
      When the librarian replaces it
      Then the old card is barred at once
      And the member has a new card with a new number

  @MEM-03
  Rule: A visitor can start joining online

    @wip
    @id-membership-online-sign-up-waits-for-proof
    Scenario: Joining online waits for the desk
      Given a visitor has filled in the online form
      When they come to the desk with a proof of address
      Then the librarian finds their form by name
      And issues the card without asking for the details again

  @MEM-04
  Rule: A child can have a card linked to an adult

    @wip
    @id-membership-family-card-linked-to-an-adult
    Scenario: A child's card is linked to an adult
      Given an adult member brings a child to join
      When the librarian issues the child a card
      Then the card is linked to the adult's card
      And notices about the child's loans go to the adult
