package main
import "fmt"
func tempconvertor(value float64,unit string){
	if unit=="K" && value<0{
		fmt.Println("Kelvin cant be negative")
		return
	}
	if unit=="C"{
		fahrenheit:=(value*9/5)+32
		Kelvin:=value+273.2
		fmt.Printf("%.2f C=%.2f F and %.2f K",value,fahrenheit,Kelvin)
	} else if unit=="F"{
		Celsius:=(value-32)*5/9
		fmt.Printf("%.2f F=%.2f C",value,Celsius)
	} else if unit=="K" && value >0{
		Celsius:=value-273.15
		fahrenheit:=(Celsius*9/5)+32
		fmt.Printf("%.2f K=%.2f C and %.2f F",value,Celsius,fahrenheit)
	} else{
		fmt.Println("invalid unit, use C F K")
	}
}
func main(){
	var temp float64
	var unit string
	fmt.Println("enter temperature\n")
	fmt.Scan(&temp)
	fmt.Println("enter unit\n")
	fmt.Scan(&unit)
	tempconvertor(temp,unit)

}