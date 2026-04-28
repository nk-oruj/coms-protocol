package utils

import (
	"fmt"
	"os"
	"time"
)

func Logf(format string, args ...any) {
	f, _ := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()

	ts := time.Now().Format("15:04:05.000")

	fmt.Fprintf(f, "[%s] ", ts)
	fmt.Fprintf(f, format+"\n", args...)
}
