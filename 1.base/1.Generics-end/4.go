package
 logutil

import
 (
    "bufio"
    "io"
    "strings"
)
func CountErrorLines(r io.Reader) (int, error){
	a := bufio.NewReader(r)
	c :=0
	for a.Scan() { 
		if strings.HasPrefix(a.Text(), "error") {
			c++
		}
	}
	return c, a.Err()
}