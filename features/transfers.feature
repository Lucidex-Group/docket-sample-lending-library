Feature: Transfers between branches

  @TRF-01
  Rule: A book can be sent to another branch

    @wip
    @id-transfers-a-book-is-sent-and-marked-in-transit
    Scenario: A book is sent and marked in transit
      Given "Dune" is on the shelf at Central
      When a librarian sends it to Eastside
      Then it is no longer on the Central shelf
      And it is shown as in transit

    @wip
    @id-transfers-arrival-puts-it-on-the-shelf
    Scenario: An arriving book goes on the shelf
      Given "Dune" is in transit to Eastside
      When Eastside scans it in
      Then it is on the Eastside shelf
      And it is no longer in transit

  @TRF-02
  Rule: A book long in transit is flagged

    @wip
    @id-transfers-overdue-transit-is-flagged
    Scenario: A book in transit for over a week is flagged
      Given "Dune" was sent to Eastside eight days ago
      And it has not been scanned in
      When the morning list is made
      Then "Dune" is on the list of books missing in transit

  @TRF-03
  Rule: A member can ask for a copy from another branch

    @wip
    @id-transfers-member-request-is-sent-on-the-next-van
    Scenario: A member asks for a copy held at another branch
      Given "Dune" is on the shelf at Westfield only
      When a member at Central asks for it
      Then it is marked to go to Central on the next van
