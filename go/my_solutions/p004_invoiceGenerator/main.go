package main
import "fmt"
type product struct{
	name string
	price float32
	quantity int16
}
func invoice(products []product){
	fmt.Println("=================================")
	fmt.Println("INVOICE")
	fmt.Println("=================================")
	fmt.Printf("%-10s %10s %10s %10s\n","product","qty","price","sub")
	var subtotal float32=0
	for _, p:= range products{
		sub:=float32(p.quantity)*p.price
		subtotal +=sub
		fmt.Printf("%-10s %10d %10.2f %10.2f\n",p.name,p.quantity,p.price,sub)
	}
	fmt.Println("----------------------------------")
	fmt.Printf("subtotal=%.2f\n",subtotal)
	fmt.Println("==================================")
	vat:= 0.15*subtotal
	fmt.Printf("vat=%.2f\n",vat)
	fmt.Println("==================================")
	total:=subtotal+vat
	fmt.Printf("%f",total)
}
func main(){
	products:=[]product{
		{
			name: "Apple",
			quantity: 2,
			price: 30,
		},
		{
			name: "mango",
			quantity: 3,
			price: 25,
		},
		{
			name: "pear",
			quantity: 1,
			price: 43,
		},
	}
	invoice(products)
}