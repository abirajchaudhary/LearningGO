package main
import(
	"fmt"
	"unicode"
	"strings"
)
func freqsentence(wordsentence string){
 lowercase:=strings.ToLower(wordsentence)
  removepunc:= func(r rune) rune{
	if unicode.IsPunct(r){
		return -1
	}
	return r
 }
 removedpuncsentence:=strings.Map(removepunc,lowercase)
 words:=strings.Fields(removedpuncsentence)
 counts:=make(map[string]int)
 for _, word := range words{
	counts[word]++
 }
 for word, count:= range counts{
	fmt.Println(word,count)
 }
}
func main(){
	 sentence:= "This is fun, i love this. is it to you?"
	freqsentence(sentence)
}