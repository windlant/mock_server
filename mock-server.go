// mock-server.go
package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	if rand.Float32() < 0.1 {
		w.WriteHeader(300)
		return
	}
	// time.Sleep(time.Duration(50+rand.Intn(150)) * time.Millisecond)
	fmt.Fprintln(w, "OK")
}

func main() {
	// 显式监听所有 IPv4 接口
	addr := "0.0.0.0:8080"
	fmt.Printf("Mock server listening on %s\n", addr)
	http.HandleFunc("/", handler)
	http.ListenAndServe(addr, nil)
}
