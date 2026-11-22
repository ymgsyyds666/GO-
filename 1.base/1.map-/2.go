package main
import "fmt"
func main() {

for i:=0;i<10;i++{
	fmt.Println(i)
}

t :=10
if t<20{
	t-=1
	fmt.Println(t)
}else{
	fmt.Println("end")
}
item :=[]string{"a", "b"}
for i,v := range item{
	fmt.Println(i,v)
}
}
