package main

import (
	"expense-tracker/src/repository"
	"expense-tracker/src/service"
	"expense-tracker/src/transport/handler"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		fmt.Println("Error loading .env file")
	}

	dbhost := os.Getenv("DB_HOST")
	dbport := os.Getenv("DB_PORT")
	dbuser := os.Getenv("DB_USER")
	dbpassword := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	dbsslmode := os.Getenv("DB_SSLMODE")

	ConnString := "host=" + dbhost + " port=" + dbport + " user=" + dbuser +
		" password=" + dbpassword + " dbname=" + dbname + " sslmode=" + dbsslmode

	db,err:= repository.NewPostgresDB(ConnString)
	

	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}

	defer db.Close()

	fmt.Println("Successfully connected to the database")


	repo := repository.NewExpenseRepository(db)
	service := service.NewExpenseService(repo)
	handler := handler.NewExpenseHandler(service)




	mux := http.NewServeMux()

	mux.HandleFunc("/", handler.HomeRoute)
	mux.HandleFunc("/expenses", handler.GetExpenses)
	mux.HandleFunc("/expense/create", handler.CreateExpense)
	mux.HandleFunc("/expense/update", handler.UpdateExpense)
	mux.HandleFunc("/expense/delete/", handler.DeleteExpense)
	mux.HandleFunc("/expense/", handler.GetExpenseByID)
	
	err = http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	log.Println("Server is running on port 8080")



	

	

}