package library

// ReceiptLine is the due-date line printed on a loan receipt, as a day in the library's own time zone.
func ReceiptLine(loan *Loan) string {
	return "Due back " + loan.Due.Format("Monday, January 2, 2006")
}
