package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type User struct {
	Name   string
	Age    int
	Job    string
	Salary []int
	Dog    map[string]string
}

func execTemplate(w http.ResponseWriter, filepath string) {
	user := User{
		"Christopher",
		56,
		"Director",
		[]int{77, 88, 99},
		map[string]string{"breed": "labrador"},
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tpl, err := template.ParseFiles(filepath)
	if err != nil {
		log.Printf("There was an error parsing the file.")
		http.Error(w, "There was an error parsing the file.", http.StatusInternalServerError)
		return
	}

	err = tpl.Execute(w, user)
	if err != nil {
		log.Printf("There was an error executing the file.")
		http.Error(w, "There was an error executing the file.", http.StatusInternalServerError)
		return
	}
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
