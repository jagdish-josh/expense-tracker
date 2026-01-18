package repository

import (
	"database/sql"
	"expense-tracker/src/domain"
	"fmt"
	"log"
	"time"
)

type ExpenseRepositoryDB struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) domain.ExpenseRepository {
	return &ExpenseRepositoryDB{db: db}
}

func (r *ExpenseRepositoryDB) CreateExpense(expense domain.Expense) error {
	query := `INSERT INTO expenses_2 (title, amount, date) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(query, expense.Title, expense.Amount, expense.Date)
	return err
}

func (r *ExpenseRepositoryDB) GetExpenseById(id string) (domain.Expense, error) {
	var expense domain.Expense
	query := `SELECT id, title, amount, date FROM expenses_2 WHERE id = $1`
	row := r.db.QueryRow(query, id)
	err := row.Scan(&expense.ID, &expense.Title, &expense.Amount, &expense.Date)
	if err != nil {
		fmt.Println("trigger in repo")
		return domain.Expense{}, err
	}

	return expense, nil
}

func (r *ExpenseRepositoryDB) UpdateExpense(expense domain.Expense) error {
	query := `UPDATE expenses_2 SET title = $1, amount = $2, date = $3 WHERE id = $4`
	_, err := r.db.Exec(query, expense.Title, expense.Amount, expense.Date, expense.ID)
	return err
}

func (r *ExpenseRepositoryDB) DeleteExpenseById(id string) error {
	query := `DELETE FROM expenses_2 WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *ExpenseRepositoryDB) ListExpense() ([]domain.Expense, error) {
	query := `SELECT id, title, amount, date FROM expenses_2`
	rows, err := r.db.Query(query)
	if err != nil {
		// log.Println("trigger on repo list all expense on list expense")
		return nil, err
	}
	defer rows.Close()

	return convertRowsToExpenses(rows)
}

func (r *ExpenseRepositoryDB) GetExpenseInDateRange(startDate, endDate time.Time) ([]domain.Expense, error) {
	query := `SELECT id, title, amount, date FROM expenses WHERE date BETWEEN $1 AND $2`
	rows, err := r.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return convertRowsToExpenses(rows)

}

func (r *ExpenseRepositoryDB) AddExpenseInDateRange(totalExpense domain.Expense, startDate, endDate time.Time) (float64, error) {
	query := `SELECT SUM(amount) FROM expenses_2 WHERE date BETWEEN $1 AND $2`
	row := r.db.QueryRow(query, startDate, endDate)

	var sum float64
	err := row.Scan(&sum)
	if err != nil {
		return 0, err
	}

	return sum, nil
}

func convertRowsToExpenses(rows *sql.Rows) ([]domain.Expense, error) {
	var expenses []domain.Expense

	for rows.Next() {
		var ex domain.Expense

		err := rows.Scan(
			&ex.ID,
			&ex.Title,
			&ex.Amount,
			&ex.Date,
		)
		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		expenses = append(expenses, ex)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return expenses, nil
}
