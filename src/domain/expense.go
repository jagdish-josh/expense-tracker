package domain


import "time"

type Expense struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Amount     float64 `json:"amount"`
	Date       time.Time `json:"date"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}


func (e Expense) IsValid() bool {
	return e.Amount > 0 && e.Title != ""
}





type ExpenseRepository interface {
	CreateExpense(expense Expense) error
	GetExpenseById(id string) (Expense, error)
	UpdateExpense(expense Expense) error
	DeleteExpenseById(id string) error
	ListExpense() ([]Expense, error)
	GetExpenseInDateRange(startDate, endDate time.Time) ([]Expense, error)
	AddExpenseInDateRange(expense Expense, startDate, endDate time.Time) (float64, error)

}

type ExpenseService interface {
    GetExpenses() ([]Expense, error)
    GetExpenseById(id string) (Expense, error)
    CreateExpense(expense Expense) error
    UpdateExpense(expense Expense) error
    DeleteExpense(id string) error

}