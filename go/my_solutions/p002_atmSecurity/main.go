package main
import "fmt"
func atmsecurity(pin int, maxattempt int){
	var userinput int
	for i:=1;i<=maxattempt;i++{
		fmt.Println("enter the pin")
		fmt.Scan(&userinput)
		if(userinput==pin){
			fmt.Println("Accepted")
			return 
		} else{
			remaining:=maxattempt-i
			if remaining>0{
				fmt.Printf("Access denired!! %d remaining",remaining)
			}
		}
		fmt.Println("Access blocked")
	}
}
func main(){
	correctpin:=1234
	maxattempt:=3
	atmsecurity(correctpin,maxattempt)
}