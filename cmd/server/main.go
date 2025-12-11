package main

import (
	"fmt"
	"log"
	"runtime"
	"time"
)

func main() {
	fmt.Println("🚀 Excel ETL Engine starting...")

	goVersion := runtime.Version()
	fmt.Printf("🔧 Go Version: %s\n", goVersion)

	fmt.Printf("🖥️ Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("🕒 Build Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println("✅ Environment initialized successfully!")

	log.Println("Server shutting down gracefully")
}
