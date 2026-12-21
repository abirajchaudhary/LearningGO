package main
	import "fmt"
	 func main(){
		fmt.Println("hello world")
		var name string="Abiraj" //using var to declare variable
		age:= 20 //used := to declare variable
		var address string = "lalitpur"
		var height= 5.4
		age++
		var isadult= age>=18
		var value1 *string //zero value
		fmt.Printf("name: %s \n",name)
		fmt.Printf("age: %d\n",age)
		fmt.Printf("address: %s\n",address)
		fmt.Printf("height: %.1f\n",height)
		fmt.Printf("adult:%t\n ",isadult)
		fmt.Printf("zero value of pointer type= %v\n ", value1)
	 }

