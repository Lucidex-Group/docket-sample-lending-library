Feature: Fines

  @FIN-01
  Rule: Paying a fine clears the balance

    @wip
    @id-fines-paying-clears-the-balance
    Scenario: Paying a fine clears the balance
      Given a member owes $2.50
      When they pay $2.50 at the desk
      Then their balance is $0.00
      And they are given a receipt

    @wip
    @id-fines-paying-at-the-kiosk
    Scenario: Paying a fine at the kiosk
      Given a member owes $1.00
      When they pay by card at the kiosk
      Then their balance is $0.00

  @FIN-02
  Rule: A waived fine records why

    @wip
    @id-fines-waived-with-a-reason
    Scenario: A fine is waived with a reason
      Given a member owes $3.00
      When a librarian waives it, saying the book was returned in the outside slot over a holiday
      Then the balance is $0.00
      And the reason is kept with the member's account
