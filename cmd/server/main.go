package main

import (
	"fmt"
	"log"
	"net/http"
)

type MyHandler struct {
	name string
}

func HelloHandler(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"message": "Hello, World!"}`)
}

func main(){
	http.HandleFunc("/", HelloHandler)
	log.Fatal(http.ListenAndServe(":8080",nil))
}
