package entity

// BillingStatus represents the payment status of a billing
type BillingStatus string

const (
	// BillingStatusUnpaid indicates the billing has not been paid
	BillingStatusUnpaid BillingStatus = "unpaid"

	// BillingStatusPartiallyPaid indicates the billing has been partially paid
	BillingStatusPartiallyPaid BillingStatus = "partially_paid"

	// BillingStatusPaid indicates the billing has been fully paid
	BillingStatusPaid BillingStatus = "paid"
)

// String returns the string representation of the billing status
func (s BillingStatus) String() string {
	return string(s)
}

// IsValid checks if the billing status is valid
func (s BillingStatus) IsValid() bool {
	switch s {
	case BillingStatusUnpaid, BillingStatusPartiallyPaid, BillingStatusPaid:
		return true
	default:
		return false
	}
}

// FromString creates a BillingStatus from a string
func FromString(s string) (BillingStatus, bool) {
	status := BillingStatus(s)
	return status, status.IsValid()
}
