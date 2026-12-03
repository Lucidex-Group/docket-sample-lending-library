Feature: Renewals

  @RNW-01
  Rule: A member can renew a loan no one else is waiting for

    @wip
    @id-renewals-renewing-a-loan-before-it-is-due
    Scenario: Renewing a loan before it is due
      Given a member has "Dune" on loan, due in 3 days
      When the member renews the loan
      Then the due date is 21 days from today

    @wip
    @id-renewals-refused-when-someone-is-waiting
    Scenario: Renewal is refused when someone is waiting
      Given a member has "Dune" on loan
      And another member has reserved "Dune"
      When the member tries to renew the loan
      Then the renewal is refused
      And the member is told someone is waiting for the book

  @RNW-02
  Rule: A member is reminded two days before a loan is due

    @wip
    @id-renewals-reminder-two-days-before-it-is-due
    Scenario: A reminder two days before a loan is due
      Given a member has "Dune" on loan, due in 2 days
      When the morning reminders are sent
      Then the member is sent a message naming "Dune" and its due date
      And the message says how to renew it
