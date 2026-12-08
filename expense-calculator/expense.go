package main

import "fmt"

// Expense represents an individual expense.
type Expense struct {
	Description string
	Amount      float64
}

// AddExpense adds a new expense to the expense list.
func AddExpense(expenses []Expense, description string, amount float64) []Expense {
	if amount <= 0 {
		fmt.Println("Expense amount must be greater than zero.")
		return expenses
	}

	newExpense := Expense{
		Description: description,
		Amount:      amount,
	}

	return append(expenses, newExpense)
}

// CalculateTotal calculates the total of all expenses.
func CalculateTotal(expenses []Expense) float64 {
	var total float64

	for _, expense := range expenses {
		total += expense.Amount
	}

	return total
}

// CalculateAverage calculates the average expense.
func CalculateAverage(expenses []Expense) float64 {
	if len(expenses) == 0 {
		return 0
	}

	return CalculateTotal(expenses) / float64(len(expenses))
}
