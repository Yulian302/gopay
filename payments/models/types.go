package models

type PaymentRequest struct {
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
	Email    string  `json:"email" binding:"required"`
}
