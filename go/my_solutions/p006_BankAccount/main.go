package main
import "fmt"
type BankAccount struct{
	owner string
	balance float64
}
func (b *BankAccount) deposit(amount float64){
	if amount<=0{
		fmt.Println("Amount must be postive")
		return
	}
	b.balance+=amount
	fmt.Printf("Deposited: %.2f || balance:%.2f\n",amount,b.balance)
}
func(b *BankAccount) withdrw(amount float64){
	if amount<=0{
		fmt.Println("amount must be positivt")
		return
	}
	if b.balance<=0 || amount> b.balance{
		fmt.Println("Insufficient balance")
		return
	}
	b.balance-=amount
	fmt.Printf("Withdrawn: %.2f || balance: %.2f\n",amount,b.balance)
}
func(b *BankAccount) getbalance()float64{
	return b.balance
}
func main(){
	account:=BankAccount{
		owner: "Abiraj",
		balance:5000,
	}
	fmt.Printf("Account holder:%s\n",account.owner)
	account.deposit(5000)
	account.withdrw(3000)
	fmt.Printf("Final balance:%.2f",account.getbalance())
}