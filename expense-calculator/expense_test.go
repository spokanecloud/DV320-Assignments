package main

import "testing"

func TestAddExpense(t *testing.T) {
	var expenses []Expense

	expenses = AddExpense(expenses, "Lunch", 25.00)

	if len(expenses) != 1 {
		t.Errorf("Expected 1 expense, got %d", len(expenses))
	}

	if expenses[0].Amount != 25.00 {
		t.Errorf("Expected 25.00, got %.2f", expenses[0].Amount)
	}
}

func TestCalculateTotal(t *testing.T) {
	expenses := []Expense{
		{Description: "Lunch", Amount: 25.00},
		{Description: "Gas", Amount: 50.00},
		{Description: "Coffee", Amount: 5.00},
	}

	result := CalculateTotal(expenses)

	expected := 80.00

	if result != expected {
		t.Errorf("Expected %.2f, got %.2f", expected, result)
	}
}

func TestCalculateAverage(t *testing.T) {
	expenses := []Expense{
		{Description: "Lunch", Amount: 20.00},
		{Description: "Gas", Amount: 40.00},
		{Description: "Coffee", Amount: 60.00},
	}

	result := CalculateAverage(expenses)

	expected := 40.00

	if result != expected {
		t.Errorf("Expected %.2f, got %.2f", expected, result)
	}
}
