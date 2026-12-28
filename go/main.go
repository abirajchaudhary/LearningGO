package main
	import "fmt"
	import "sort"
	 func lesson1(){
		fmt.Println("hello world")
		var name string="Abiraj" //using var to declare variable
		var age uint8 = 20 //modified it to understand integers type; here i used uint8 for memory optimization
		var address string = "lalitpur"
		var height float32= 5.4
		age++
		var isadult= age>=18
		var value1 *string //zero value
		fmt.Printf("name: %s \n",name)
		fmt.Printf("age: %d\n",age)
		fmt.Printf("address: %s\n",address)
		fmt.Printf("height: %.1f\n",height)
		fmt.Printf("adult:%t\n ",isadult)
		fmt.Printf("zero value of pointer type= %v\n ", value1)
		//var x uint8
		fmt.Println("throw intger overflow")
		//x=267  range of uint8 0-255; showcasing overflow
		x:=5
		y:=8
		fmt.Println("x<y:",x<y)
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
			x:=20 // variable shadowing
			if true{
				x:=10
				fmt.Println(x)
			}
			fmt.Println(x)
	}
	func comp(){
		c1:=complex(3,5) //learning how to intialize and print complex numbers
		c2:=4+3i
		c3:=c1+c2 
		fmt.Println("Add=",c3) 
		re:=real(c3)
		img:=imag(c3)
		fmt.Println(re,img)
	}
	func lessonBoolean(){
		const(
			freedeliveryabove=1500
			mincouponorder=500
		)
		cartotal:=1800
		age:=18
		isloggedin:=true
		isPremiumMember:=false
		hasCoupon:=true
		iteminstock:=true
		containsrestricteed:=true
		cancheckout:= isloggedin && iteminstock && cartotal>0
		freedelivery:= cartotal>freedeliveryabove || isPremiumMember
		couponapplied:= hasCoupon && cartotal>=mincouponorder
		canbuyrestricted:= !containsrestricteed || age>=18
		orderapproved:= cancheckout && canbuyrestricted
		fmt.Printf("%t\n",cancheckout)
		fmt.Printf("%t\n",freedelivery)
		fmt.Printf("%t\n",couponapplied)
		fmt.Printf("%t\n",canbuyrestricted)
		fmt.Printf("%t\n",orderapproved)
		if orderapproved{
			fmt.Println("order approved")
		} else{
			fmt.Println("Not approved")
		}
	}
	func test(){
		fruits:= []string{"apple","banana","mango"}
		for _, v:=range fruits{
			fmt.Println(v)
		}
		p1:="C:\\Users\\LOQ\\Desktop\\new" //understanding how raw literals work; used in SQL and JSON templates
		p2:=`C:\\Users\\LOQ\\Desktop\\new`
		fmt.Println(p1)
		fmt.Println(p2)
		poem:=`timi lai dekhe paxi
		k bhannu bhayo
		kei bhanina`
		fmt.Println(poem)
		name:= "Abiraj" // understanding how raw literals are used for JSON template
		age:=20
		body:=fmt.Sprintf(`{"name"="%s","age"="%d"}`,name,age)
		fmt.Println(body)
		var a float32=5.6
		var b float64=float64(a)
		fmt.Println(b)
	}
	func array(){
		var arr[4]int //basic syntax of an array
		arr[0]=1
		arr[1]=2
		arr[2]=3
		arr[3]=4
		arr1:=[4]int{1,2,3,4}
		fmt.Println(arr[0]) 
		fmt.Println(arr[0:2]) //arrya slicing 
		for i:=0;i<len(arr);i++{ 			//printing array using loop
			fmt.Println(arr[i])
		}
		fmt.Println(arr==arr1)  //comparison of an array
		arr2:=[4]int{4,2,3,1} //sorting of an array
		sort.Ints(arr2[:])
		fmt.Println(arr2)
		s:=make([]int,3,5)
		for i:=0;i<3;i++{
			s[i]=i+1
		}
		fmt.Println(s)
	}
	type person struct{
		name string
		age int
	}
	 func main(){
		lesson1()
		lessonConstant()
		comp()
		lessonBoolean()
		test()
		array()
		p:=new(person)
		p.name= "Abiraj"
		p.age=20
		fmt.Println(p)
		ages:= make(map[string]int) //map
		ages["A"]=20
		ages["B"]=25
		fmt.Println("B's age:",ages ["B"])
	 }
	 	 

