package main

import (
    "log"
    "net/http"
)

func homePage(w http.ResponseWriter, r *http.Request) {
    http.ServeFile(w, r, "static/home.html")
}

func sareesPage(w http.ResponseWriter, r *http.Request) {
    http.ServeFile(w, r, "static/sarees.html")
}

func aboutPage(w http.ResponseWriter, r *http.Request) {
    http.ServeFile(w, r, "static/about.html")
}

func contactPage(w http.ResponseWriter, r *http.Request) {
    http.ServeFile(w, r, "static/contact.html")
}

func main() {
    // Serve static files (CSS, JS, Images) from the "static" folder
    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    // Routes for your pages
    http.HandleFunc("/", homePage)
    http.HandleFunc("/sarees", sareesPage)
    http.HandleFunc("/about", aboutPage)
    http.HandleFunc("/contact", contactPage)

    log.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", nil)) // 0.0.0.0 is default, you can just use :8080
}
