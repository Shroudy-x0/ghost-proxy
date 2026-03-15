package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintf(w, "Ghost-Protocol Traffic Inspector!\n")
		fmt.Printf("\n[+] New Connection from: %s\n", r.RemoteAddr)
		fmt.Printf("[+] HTTP Method: %s\n", r.Method)
		fmt.Printf("[+] Target URL: %s\n", r.URL)
		

		fmt.Println("[+] Headers:")
		for headerName, headerValues := range r.Header {
			for _, value := range headerValues {
				fmt.Printf("    %s: %s\n", headerName, value)
			}
		}
		fmt.Println("--------------------------------------------------")
	})

	fmt.Println("Starting Ghost-Protocol on port 8080...")
	http.ListenAndServe(":8080", nil)
}