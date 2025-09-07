package main

import(
	"fmt"
	"net/http"
	"github.com/gorilla/mux"
	"web_crawler/crawler"

)


func main(){
	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/{vin}", crawler.Crawl)

	fmt.Println("up and running on port 8000")
	http.ListenAndServe(":8000", router)
}