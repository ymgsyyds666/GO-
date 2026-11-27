package
 logger

import
 (
    "os"
    "path/filepath"
    "time"
)
func LogFileName(prefix string, t time.Time) string{
	return prefix +"_"+t.Format("20060102")+".log"
}
