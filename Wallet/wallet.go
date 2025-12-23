package Wallet

import "fmt"

type Wallet struct {
	Balance float64
}

func (w *Wallet) AddMoney(amount float64) {
	if amount <= 0 {
		fmt.Println("Amount must be positive!")
		return
	}
	w.Balance += amount
	fmt.Println("Added:", amount)
}

func (w *Wallet) SpendMoney(amount float64) {
	if amount <= 0 {
		fmt.Println("Amount must be positive!")
		return
	}
	if amount > w.Balance {
		fmt.Println("Not enough balance!")
		return
	}
	w.Balance -= amount
	fmt.Println("Spent:", amount)
}

func (w Wallet) GetBalance() float64 {
	return w.Balance
}

type Transaction struct {
	Type   string
	Amount float64
}

func (w Wallet) ProcessTransactions(trans []Transaction) {
	fmt.Println("Transaction history:")
	if len(trans) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for i, t := range trans {
		fmt.Println(i+1, ".", t.Type, "-", t.Amount)
	}
}

func RunWallet() {
	wallet := Wallet{Balance: 0}
	transactions := make([]Transaction, 0)

	for {
		fmt.Println("\nWallet Menu")
		fmt.Println("1. Add money")
		fmt.Println("2. Spend money")
		fmt.Println("3. Process transactions (show history)")
		fmt.Println("4. Show balance")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var input int
		fmt.Scanln(&input)

		if input == 0 {
			return
		}

		switch input {
		case 1:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)
			wallet.AddMoney(amount)
			transactions = append(transactions, Transaction{"add", amount})

		case 2:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)
			before := wallet.GetBalance()
			wallet.SpendMoney(amount)
			after := wallet.GetBalance()

			if after != before {
				transactions = append(transactions, Transaction{"spend", amount})
			}

		case 3:
			fmt.Println("Processing transactions...")
			wallet.ProcessTransactions(transactions)

		case 4:
			fmt.Println("Current balance: ", wallet.GetBalance())

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
