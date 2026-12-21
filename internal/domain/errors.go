package domain

import "errors"

var (
	ErrCustomerNotFound      = errors.New("customer not found")
	ErrCustomerAlreadyExists = errors.New("customer already exists")
	ErrCustomerInvalid       = errors.New("customer invalid")
	ErrCustomerInternal      = errors.New("customer internal")
	ErrCustomerExternal      = errors.New("customer external")
	ErrCustomerValidation    = errors.New("customer validation")
	ErrOrderNotFound         = errors.New("order not found")
	ErrOrderAlreadyExists    = errors.New("order already exists")
	ErrOrderInvalid          = errors.New("order invalid")
	ErrOrderInternal         = errors.New("order internal")
	ErrOrderExternal         = errors.New("order external")
	ErrOrderValidation       = errors.New("order validation")
	ErrPartnerNotAvailable   = errors.New("delivery partner not available")
	ErrPartnerNotFound       = errors.New("delivery partner not found")
	ErrPartnerAlreadyExists  = errors.New("delivery partner already exists")
	ErrOrderNotCancellable   = errors.New("Order can not be canceled")
	ErrPartnerOrderMismatch  = errors.New("Partner mismatch")
	ErrInvalidOrderStatus    = errors.New("invalid order status")
)
