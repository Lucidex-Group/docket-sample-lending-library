Feature: Reports

  @RPT-01
  Rule: Each morning shows yesterday's loans and returns by branch

    @wip
    @id-reports-daily-loans-and-returns-by-branch
    Scenario: Yesterday's loans and returns by branch
      Given Central lent 2 books and took 1 back yesterday
      And Eastside lent 1 book
      When the manager opens the daily report
      Then Central shows 2 loans and 1 return
      And Eastside shows 1 loan and no returns

  @RPT-02
  Rule: Each branch sees its overdue loans

    @wip
    @id-reports-overdue-list-for-each-branch
    Scenario: The overdue list for a branch
      Given three loans from Eastside are overdue
      When the Eastside manager opens the overdue list
      Then the three loans are listed, longest overdue first

  @RPT-03
  Rule: The month's most borrowed titles are listed

    @wip
    @id-reports-top-titles-of-the-month
    Scenario: The most borrowed titles of the month
      Given "Dune" was borrowed 14 times in November
      When the manager opens November's popular titles
      Then "Dune" is near the top with 14 loans
