package main

import (
	"io"
	"fmt"
	"log"
	"net/url"
	"net/http"
	"net/http/httputil"
)

func main() {
	log.Println("Starting")

	http.HandleFunc("/", servePage)
	http.HandleFunc("/api/users", getUsers)
	http.HandleFunc("/api/users/add", addUser)
	http.HandleFunc("/api/users/update", updateUser)
	http.HandleFunc("/api/users/delete", deleteUser)

	log.Println("Server is listening on port 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func servePage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./index.html")
}

// NOTE: discards URL parameters
func fwdToBackend(w http.ResponseWriter, r *http.Request, method string, URL string) {
	u, err := url.Parse(URL)
	if err != nil {
		log.Fatalf("fwdToBackend: %s", err)
	}
	u.RawQuery = r.URL.Query().Encode()

	req, err := http.NewRequest(method, u.String(), r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, string(resBody))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	fwdToBackend(w, r, http.MethodGet, "http://backend:8080/users")
}

func addUser(w http.ResponseWriter, r *http.Request) {
	fwdToBackend(w, r, http.MethodGet, "http://backend:8080/users/add")
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	fwdToBackend(w, r, http.MethodGet, "http://backend:8080/users/update")
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	fwdToBackend(w, r, http.MethodGet, "http://backend:8080/users/delete")
}

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
}

func printRequest(r *http.Request) {
	reqDump, err := httputil.DumpRequest(r, true)
	if err != nil {
		log.Fatalf("printRequest: %s", err)
	}

	fmt.Printf("REQUEST:\n%s", string(reqDump))
}
