package service

import (
	"expense-tracker/src/domain"
	"log"
)

type ExpenseService struct {
	ExpenseRepository domain.ExpenseRepository
}

func NewExpenseService(ExpenseRepository domain.ExpenseRepository) *ExpenseService {
	return &ExpenseService{ExpenseRepository: ExpenseRepository}
}

func (s *ExpenseService) GetExpenses()([]domain.Expense, error){
	expenses,err := s.ExpenseRepository.ListExpense()
	if err != nil {
		log.Println("Error retrieving expenses:", err)
		
		return nil, err
	}
	return expenses,nil

}


func (s *ExpenseService) GetExpenseById(id string) (domain.Expense, error) {
	expense, err := s.ExpenseRepository.GetExpenseById(id)
	if err != nil {
		log.Println("Error retrieving expense:", err)
		return domain.Expense{}, err
	}
	return expense, nil
}
func (s *ExpenseService) CreateExpense(expense domain.Expense) error {
	err := s.ExpenseRepository.CreateExpense(expense)
	if err != nil {
		log.Println("Error creating expense:", err)
		return err
	}
	return nil
}

func (s *ExpenseService) UpdateExpense(expense domain.Expense) error {
	err := s.ExpenseRepository.UpdateExpense(expense)
	if err != nil {
		log.Println("Error updating expense:", err)
		return err
	}
	return nil
}

func (s *ExpenseService) DeleteExpense(id string) error {
	err := s.ExpenseRepository.DeleteExpenseById(id)
	if err != nil {
		log.Println("Error deleting expense:", err)
		return err
	}
	return nil
}

