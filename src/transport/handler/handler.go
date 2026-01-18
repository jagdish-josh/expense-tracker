package handler

import (
	"expense-tracker/src/domain"
	"fmt"
	"log"
	"net/http"
	"encoding/json"
	"strings"
 	"strconv"
	"time"
	
)

type ExpenseHandler struct {
	ExpenseService domain.ExpenseService
}

func NewExpenseHandler(ExpenseService domain.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{ExpenseService: ExpenseService}
}



func (h *ExpenseHandler) HomeRoute(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Expense Tracker API"))
}



func (h *ExpenseHandler) GetExpenses(w http.ResponseWriter, r *http.Request) {
	expenses,err := h.ExpenseService.GetExpenses()
	if err != nil {
		http.Error(w, "Failed to get expenses", http.StatusInternalServerError)
		return
	}
		
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(expenses)

	 if err != nil {
		log.Println("Error encoding expenses to JSON:", err)
		http.Error(w, "Failed to encode expenses", http.StatusInternalServerError)
		return


	}
}




func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {

	
    if err := r.ParseForm(); err != nil {
        http.Error(w, "failed to parse form", http.StatusBadRequest)
        return
    }

    var req domain.Expense

    title := r.FormValue("title")
   

    amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
    if err != nil {
        http.Error(w, "invalid amount format", http.StatusBadRequest)
        return
    }

    date, err := time.Parse(time.RFC3339, r.FormValue("date"))
  
	
	log.Println("title: ", title)
    log.Println("amount: ", amount)
    log.Println("date: ", date)
	
	if err != nil {
        http.Error(w, "invalid date format", http.StatusBadRequest)
        return
    }
  
	req.Title = title
	req.Amount = amount
	req.Date = date
	


	err = h.ExpenseService.CreateExpense(req)
	if err != nil {
		http.Error(w, "Failed to create expense", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Expense created successfully"))
	

	
	fmt.Println("CreateExpense called")
}


func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	var req domain.Expense
	fmt.Println("UpdateExpense called")

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}
	id:= r.FormValue("id")
	title:= r.FormValue("title")
	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil {
		http.Error(w, "invalid amount format", http.StatusBadRequest)
		return
	}

	date, err := time.Parse(time.RFC3339, r.FormValue("date"))
	if err != nil {
		http.Error(w, "invalid date format", http.StatusBadRequest)
		return
	}
	req.Title = title
	req.Amount = amount
	req.Date = date
	req.ID = id

	fmt.Println("res: ",req.Title, req.Amount, req.Date, req.ID)
	err = h.ExpenseService.UpdateExpense(req)

	if err != nil {
		http.Error(w, "Failed to update expense", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Expense updated successfully"))

	fmt.Println("UpdateExpense called")
	
}



func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path	

	id := strings.TrimPrefix(path, "/expense/delete/")
	if id == "" || id == path {
		http.Error(w, "missing expense id", http.StatusBadRequest)
		return
	}
	fmt.Println("ID received:", id)

	err := h.ExpenseService.DeleteExpense(id)
	if err != nil {
		http.Error(w, "Failed to delete expense", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Expense deleted successfully"))
	
	fmt.Println("DeleteExpense called")
}



func (h *ExpenseHandler) GetExpenseByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	id := strings.TrimPrefix(path, "/expense/")
	if id == "" || id == path {
		http.Error(w, "missing expense id", http.StatusBadRequest)
		return
	}
	fmt.Println("ID received:", id)

	expense, err := h.ExpenseService.GetExpenseById(id)
	if err != nil {
		http.Error(w, "Failed to get expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(expense)
	if err != nil {
		log.Println("Error encoding expense to JSON:", err)
		http.Error(w, "Failed to encode expense", http.StatusInternalServerError)
		return
	}


	fmt.Println("GetExpenseByID called")
}
