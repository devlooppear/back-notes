package logs

import (
	"fmt"
	"time"
)

func logPrefix(level string) string {
	return fmt.Sprintf("%s [%s]", time.Now().Format("2006-01-02 15:04:05"), level)
}

func Info(message string){
	fmt.Printf("%s %s\n", logPrefix("INFO"),message)
}

func Warning(message string) {
	fmt.Printf("%s %s\n", logPrefix("WARNING"), message)
}

func Error(message string) {
	fmt.Printf("%s %s\n", logPrefix("ERROR"), message)
}