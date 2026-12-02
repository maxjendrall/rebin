package main

import (
	"io"
	"net/http"
    "fmt"
    "time"
    "os"
    "io/ioutil"
)
const (
    postsDir = "./posts.ign/"
)

const terminalGuide = `REBIN  /  terminal paste
-----------------------

Send text    printf 'hello\n' | nc localhost 1337
Read paste   curl http://localhost:8000/PASTE_ID

Replace PASTE_ID with the ID from the upload receipt.
`

func rootView(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	id := r.URL.Path[1:]
	if id == "" {
		io.WriteString(w, terminalGuide)
		return
	}
	data := dataHandler(id)
	if data == "nil" {
		fmt.Fprintf(w, "REBIN  /  paste not found\n\nID      %s\nHelp    curl http://localhost:8000/\n", id)
		return
	}
	fmt.Fprintf(w, "REBIN  /  paste\n\nID        %s\nAccessed  %s\n\n", id, time.Now().Format("2006-01-02 15:04:05"))
	io.WriteString(w, data)
}

func statsView(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "<h1>Analytics page</h1>")
    files, err := ioutil.ReadDir(postsDir)
    if err != nil {
        fmt.Print(err)
    }

    for _, f := range files {
        io.WriteString(w, f.Name() + "\n")
    }
}

func breadView(w http.ResponseWriter, r *http.Request) {
    io.WriteString(w, "Yummy;")
}

func read(id string) string {
    b, err := ioutil.ReadFile(postsDir + id) // just pass the file name
    if err != nil {
        fmt.Print(err)
    }
    return string(b)
}

func dataHandler(id string) string {
    if _, err := os.Stat(postsDir + id); err == nil {
        return read(id)
    } else {
        return "nil"
    }
}

func main() {
	http.HandleFunc("/", rootView)
    http.HandleFunc("/bread", breadView)
    http.HandleFunc("/stats", statsView)
    fmt.Println("Listening on http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}
