package main
import (
	"fmt"
	"net/http"
	"runtime"
)
func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))

	fmt.Println("Launch server...")
	if err := http.ListenAndServe("0.0.0.0:8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
