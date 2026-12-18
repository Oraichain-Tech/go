package ledger

import "errors"

type Status int

const (
	Funded Status = iota
	Released
	Refunded
)

type Escrow struct {
	Buyer   int64
	Seller  int64
	Arbiter int64
	Amount  int64
	Status  Status
}

// buyer_id = 1, seller_id =2 arbiter_id=3
// map[1][2]
//[id]buyer{
//buyer 1
//seller 2
//arbiter 3
//amount that has been transacted
// status relased, refunded
//}

var (
	ErrNotFound      = errors.New("not found")
	ErrNotAuthorized = errors.New("not authorized")
	ErrBadStatus     = errors.New("bad status")
	ErrOverflow      = errors.New("overflow")
	ErrBadAmount     = errors.New("Bad Amount")
)

type Ledger struct {
	balances map[int64]int64
	escrows  map[int64]Escrow
}

func New() *Ledger {
	return &Ledger{
		// balances map
		balances: map[int64]int64{},
		escrows:  map[int64]Escrow{},
	}
}

func (l *Ledger) PutEscrow(id int64, escrow Escrow) {
	l.escrows[id] = escrow
}

func (l *Ledger) SetBalance(account, amount int64) {
	l.balances[account] = amount
}

func (l *Ledger) Balance(account int64) int64 {
	return l.balances[account]
}

func (l *Ledger) Escrow(id int64) (Escrow, bool) {
	escrow, ok := l.escrows[id]
	return escrow, ok
}

func (l *Ledger) Release(caller, escrowID int64) error {
	// Implement this function.

	// there is a request that comes in
	// if the buyers account is in the map, if not return not found
	// if balance amount is less 0, return balance is negative
	// check if seller is in the ledger as well, if the seller is not in the ledger,we return not found
	// arbiter status is IMPORTANT, check if its equal to the caller
	// we have some id here that points to the escrow, check if that exists
	// if exists we check if the arbiter, buyer and seller are all in the escrow struct
	// we check the status of the escrow, to see if it is of status relased or refunded, funded
	// if its funded we can release the funds, if its relased already, return bad status, if its refunded return bad status
	// we set the escrows status as released.
	//
	escrowStruct, err := l.Escrow(escrowID)
	if err {
		return ErrNotFound
	}

	buyerID := escrowStruct.Buyer
	sellerID := escrowStruct.Seller
	arbiterID := escrowStruct.Arbiter
	escrowStatus := escrowStruct.Status
	escrowAmount := escrowStruct.Amount

	originalSellerBalance := l.balances[sellerID]
	originalBuyerBalance := l.balances[buyerID]

	if buyerID == 0 {
		return ErrNotFound
	} else if sellerID == 0 {
		return ErrNotFound
	} else if arbiterID == 0 {
		return ErrNotFound
	}

	if caller != arbiterID {
		return ErrNotAuthorized
	}

	// check status of the escrow
	if escrowStatus != Funded {
		return ErrBadStatus
	}

	//check for overflow conditions here, not too sure though
	l.SetBalance(sellerID, escrowAmount)
	// do a check that user balance is correct, revert transaction
	if originalSellerBalance != l.balances[sellerID]-escrowAmount || originalBuyerBalance != l.balances[buyerID]+escrowAmount {
		l.SetBalance(buyerID, originalBuyerBalance)
		l.SetBalance(sellerID, originalSellerBalance)
		escrowStruct.Status = Refunded
		return ErrBadAmount
	}

	escrowStruct.Status = Released

	if l.balances[caller] != 0 {
		return ErrNotFound
	}

	return ErrNotFound
}
