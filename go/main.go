package main
	import "fmt"
	 func lesson1(){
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
	 func lessonConstant(){
		const(
			shopname="GoSikauu" //used unsigned const for learing
			deliveryfee=100
			freedeliveryabove=1000
			)
			type ProgramStatus int //learning how to use iota and printing its value as well
			const(
				debug ProgramStatus=iota
				info
				warning
				err
			)
			userstatus:=warning
			fmt.Println(shopname,deliveryfee,freedeliveryabove)
			fmt.Printf("%d\n",userstatus)
			type weekStatus int //another example of using iota
			const(
				Sunday weekStatus=iota+1
				Monday
				Tuesday
				Wednesday
				Thursday
				Friday
				Saturday
			)
			daystatus:= Wednesday
			fmt.Printf("%d\n",daystatus)
	}
	 func main(){
		lesson1()
		lessonConstant()
	 }
	 	 

