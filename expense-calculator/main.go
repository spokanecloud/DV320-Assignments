package main

import "fmt"

func main() {

	// Create an empty expense list.
	var expenses []Expense

	// Add expenses.
	expenses = AddExpense(expenses, "Lunch", 25.00)
	expenses = AddExpense(expenses, "Gas", 50.00)
	expenses = AddExpense(expenses, "Coffee", 5.00)

	// Display individual expenses.
	fmt.Println("===== EXPENSE TRACKER =====")

	for _, expense := range expenses {
		fmt.Printf("%s: $%.2f\n",
			expense.Description,
			expense.Amount)
	}

	// Calculate total expenses.
	total := CalculateTotal(expenses)

	// Calculate average expenses.
	average := CalculateAverage(expenses)

	// Display results.
	fmt.Println("---------------------------")
	fmt.Printf("Total Expenses: $%.2f\n", total)
	fmt.Printf("Average Expense: $%.2f\n", average)
}
