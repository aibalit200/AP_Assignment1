package bank

import (
	"errors"
	"fmt"
)

type Transaction struct {
	Number uint64
	ID     string
	Amount float64
}

type BankAccount struct {
	AccountNumber      string
	HolderName         string
	Balance            float64
	TransactionCounter uint64
	History            []Transaction
}

func (account *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	account.Balance += amount
	account.TransactionCounter++
	account.History = append(account.History, Transaction{account.TransactionCounter, "Deposit", amount})
	return nil
}

func (account *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > account.Balance {
		return errors.New("not enough cash")
	}
	account.Balance -= amount
	account.TransactionCounter++
	account.History = append(account.History, Transaction{account.TransactionCounter, "Withdraw", amount})
	return nil
}

func (account *BankAccount) GetBalance() float64 {
	return account.Balance
}

func (account *BankAccount) PrintHistory() {
	for _, transaction := range account.History {
		fmt.Println("Number:", transaction.Number, "Transaction ID:", transaction.ID, "Amount:", transaction.Amount)
	}
}

func BankMenu() {
	account := &BankAccount{
		AccountNumber: "1",
		HolderName:    "aibalit200",
		Balance:       0,
	}
	for {
		fmt.Println("\nBank Menu: \n1.Deposit; \n2.Withdraw; \n3.Get Balance; \n4.Print History; \n0.Exit.")
		var input int
		if _, err := fmt.Scanln(&input); err != nil {
			fmt.Println("Invalid input")
			var clear string
			fmt.Scanln(&clear)
			continue
		}
		switch input {
		case 1:
			var amount float64
			fmt.Print("Enter deposit amount: ")
			if _, err := fmt.Scanln(&amount); err != nil {
				fmt.Println("Invalid amount")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			}
		case 2:
			var amount float64
			fmt.Print("Enter withdrawal amount: ")
			if _, err := fmt.Scanln(&amount); err != nil {
				fmt.Println("Invalid amount")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			}
		case 3:
			fmt.Println("Current balance:", account.GetBalance())
		case 4:
			account.PrintHistory()
		case 0:
			return
		default:
			fmt.Println("Invalid input")
		}
	}
}
