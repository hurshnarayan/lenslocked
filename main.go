package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/hurshnarayan/lenslocked/views"
)

type User struct {
	Name   string
	Age    int
	Job    string
	Salary []int
	Dog    map[string]string
}

func execTemplate(w http.ResponseWriter, filepath string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tpl, err := views.Parse(filepath)
	if err != nil {
		log.Printf("There was an error parsing the file.")
		http.Error(w, "There was an error parsing the file.", http.StatusInternalServerError)
		return
	}
	tpl.Execute(w, nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	execTemplate(w, "templates/home.tmpl.html")
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
	execTemplate(w, "templates/contact.tmpl.html")
}

func faqHandler(w http.ResponseWriter, r *http.Request) {
	execTemplate(w, "templates/faq.tmpl.html")
}

func main() {
	r := chi.NewRouter()
	r.Get("/", homeHandler)
	r.Get("/contact", contactHandler)
	r.Get("/faq", faqHandler)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Page not found", http.StatusNotFound)
	})

	fmt.Println("Starting server on :3000...")
	http.ListenAndServe(":3000", r)
}
