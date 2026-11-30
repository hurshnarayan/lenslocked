package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tpl, err := template.ParseFiles("templates/home.tmpl.html")
	if err != nil {
		log.Printf("There was an error parsing the file.")
		http.Error(w, "There was an error parsing the file.", http.StatusInternalServerError)
		return
	}

	err = tpl.Execute(w, nil)
	if err != nil {
		log.Printf("There was an error executing the file.")
		http.Error(w, "There was an error executing the file.", http.StatusInternalServerError)
	}
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<h1>Contact</h1><p>To get in touch, email me at: <a href=\"mailto:harsh.narayan@pm.me\">harsh.narayan@pm.me</a></p>`)
}

func faqHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, ` <div class="container">
        <h1>Frequently Asked Questions</h1>

        <div class="faq">
            <h3>1. What is this website?</h3>
            <p>This is a demo website created for testing purposes.</p>
        </div>

        <div class="faq">
            <h3>2. How do I create an account?</h3>
            <p>Click the Sign Up button and enter your name, email, and password.</p>
        </div>

        <div class="faq">
            <h3>3. Is this service free?</h3>
            <p>Yes, this is a dummy service and is completely free to use.</p>
        </div>

        <div class="faq">
            <h3>4. How can I contact support?</h3>
            <p>You can contact our support team at support@example.com.</p>
        </div>

        <div class="faq">
            <h3>5. Can I delete my account?</h3>
            <p>Yes, you can delete your account from the account settings page.</p>
        </div>
    </div>`)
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
