package service

import (
	"expense-tracker/src/domain"
	"testing"
	"time"
)

type FakeExpenseRepo struct {
	ListFn   func() ([]domain.Expense, error)
	GetFn    func(string) (domain.Expense, error)
	CreateFn func(domain.Expense) error
	UpdateFn func(domain.Expense) error
	DeleteFn func(string) error
}

func (f *FakeExpenseRepo) ListExpense() ([]domain.Expense, error) {
	return f.ListFn()

}
func (f *FakeExpenseRepo) GetExpenseById(id string) (domain.Expense, error) {
	return f.GetFn(id)
}
func (f *FakeExpenseRepo) CreateExpense(expense domain.Expense) error {
	return f.CreateFn(expense)
}
func (f *FakeExpenseRepo) UpdateExpense(expence domain.Expense) error {
	return f.UpdateFn(expence)
}
func (f *FakeExpenseRepo) DeleteExpenseById(id string) error {
	return f.DeleteFn(id)
}
func (f FakeExpenseRepo) AddExpenseInDateRange(expense domain.Expense, startDate, endDate time.Time) (float64, error) {
	return 0, nil
}
func (f *FakeExpenseRepo) GetExpenseInDateRange(startTime time.Time, endTime time.Time) ([]domain.Expense, error) {
	return nil, nil
}

func TestGetExpenses(t *testing.T) {
	FakeRepo := &FakeExpenseRepo{
		ListFn: func() ([]domain.Expense, error) {
			now := time.Now()
			return []domain.Expense{
				{
					ID:        "qwertyuioplkjhgfdsazxcvbnm,",
					Title:     "dinner",
					Amount:    100,
					Date:      now,
					CreatedAt: now,
					UpdatedAt: now,
				},
			}, nil
		},
	}
	service := NewExpenseService(FakeRepo)

	result, err := service.GetExpenses()

	if err != nil {
		t.Fatalf("expected no error, got  %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("len of result is not one it is:, %v", len(result))
	}

}

func TestCreateExpense(t *testing.T) {
	FakeRepo := &FakeExpenseRepo{
		CreateFn: func(domain.Expense) error {
			return nil
		},
	}
	service := NewExpenseService(FakeRepo)
	fakedata := domain.Expense{
		Title:  "dinner",
		Amount: 100,
		Date:   time.Now(),
	}

	err := service.CreateExpense(fakedata)

	if err != nil {
		t.Fatalf("failing test for correct input error: %v", err)
	}

}

func TestGetExpenseByID(t *testing.T) {
	FakeRepo := &FakeExpenseRepo{
		GetFn: func(s string) (domain.Expense, error) {
			now := time.Now()
			return domain.Expense{
				ID:        "qwertyuioplkjhgfdsazxcvbnm,",
				Title:     "dinner",
				Amount:    100,
				Date:      now,
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
	}
	service := NewExpenseService(FakeRepo)
	service.GetExpenseById("qwertyuioplkjhgfdsazxcvbnm")

}

func TestUpdateExpense(t *testing.T) {
	FakeRepo := &FakeExpenseRepo{
		UpdateFn: func(domain.Expense) error {
			return nil
		},
	}
	service := NewExpenseService(FakeRepo)
	fakedata := domain.Expense{
		Title:  "dinner",
		Amount: 100,
		Date:   time.Now(),
	}

	err := service.UpdateExpense(fakedata)

	if err != nil {
		t.Fatalf("fail to update error: %v", err)
	}

}

func TestDeleteExpence(t *testing.T) {
	FakeRepo := &FakeExpenseRepo{
		DeleteFn: func(s string) (error) {
			return  nil
		},
	}
	service := NewExpenseService(FakeRepo)
	err := service.DeleteExpense("qwertyuioplkjhgfdsazxcvbnm")

	if err != nil{
		t.Fatalf("failing test to delete expense")
	}

}
