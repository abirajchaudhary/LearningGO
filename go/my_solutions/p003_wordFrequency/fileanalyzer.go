package main
import(
	"fmt"
	"unicode"
	"strings"
	"os"
)
func analyzer(){
	data,err:=os.ReadFile("rochak.txt")
	if err!=nil{
		fmt.Println("something went wrong")
		return
	}
	lowerdata:=strings.ToLower(string(data))
	removepunc:= func (r rune)rune{
		if unicode.IsPunct(r){
		return -1
	}
	return r
	}
	final:= strings.Map(removepunc,lowerdata)
	words:= strings.Fields(final)
	counts:=make(map[string]int)
	for _, word:= range words{
		counts[word]++
	}
	for word,count:=range counts{
		fmt.Println(word,count)
	}
}
func main(){
	analyzer()
}
