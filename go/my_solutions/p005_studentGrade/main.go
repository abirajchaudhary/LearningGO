package main
import(
	"fmt"
)
type student struct{
	name string
	marks []float64
}
func (s student) average() float64{
	if len(s.marks)==0{
		return 0
	}
	for _, mark:=range s.marks{
	if mark>100 || mark<0{
		fmt.Println("Marks must be within 0 and 100")
		return 0
	}
	}
	var total float64=0
	for _, mark:= range s.marks{
			total= total+mark
	}
	return total/float64(len(s.marks))
}
func (s student) grade() string{
	avg:=s.average()
	switch{
	case avg>=90:
		return "A+"
	case avg>=80:
		return "A"
	case avg>=70:
		return "B"
	case avg>=60:
		return "C"
	case avg>=50:
		return "D"
	default:
		return "F"
	}

}
func (s student) highest()float64{
	if len(s.marks)==0{
		return 0
	}
	high:=s.marks[0]
	if s.marks[0]==0{
		return 0
	}
	for i:=1;i<len(s.marks);i++{
		if s.marks[i]>high{
			high=s.marks[i]
		}
	}
	return high
}
func (s student) lowest()float64{
	if len(s.marks)==0{
		return 0
	}
	var low float64
	low=s.marks[0]
	for i:=1;i<len(s.marks);i++{
			if s.marks[i]<low {
				low=s.marks[i]
			}
	}
	return low
}
func main(){
	studentcard:=student{
		name: "abiraj",
		marks:[]float64{80,76,66,78},
	}
	fmt.Println("Student report card")
	fmt.Println("----------------------------")
	fmt.Printf("Name: %s\n",studentcard.name)
	for i,m:= range studentcard.marks{
		fmt.Printf("Subject %d: %.2f\n",i+1,m)
	}
	fmt.Println("----------------------------")
	fmt.Printf("Average:%.2f\n",studentcard.average())
	fmt.Printf("grade:%s\n",studentcard.grade())
	fmt.Printf("Highest marks:%.2f\n",studentcard.highest())
	fmt.Printf("lowest mark:%.2f\n",studentcard.lowest())
}