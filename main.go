package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/index.html",
	),
	)

	tmpl.ExecuteTemplate(w, "base", nil)
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h3>Current Server Time:</h3><p>%s</p>", time.Now().Format("15:04:05"))
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	user := User{
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
	}
	jsonData, err := json.Marshal(user)

	fmt.Println(string(jsonData))

	req, err := http.NewRequest(
		http.MethodPost,
		"https://jsonplaceholder.typicode.com/users",
		bytes.NewBuffer(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)

	body, err := io.ReadAll(resp.Body)

	var createdUser User
	err = json.Unmarshal(body, &createdUser)

	fmt.Printf("%+v\n", createdUser)

	tmpl := template.Must(
		template.ParseFiles(
			"templates/user-card.html"),
	)

	tmpl.Execute(w, createdUser)

	if err != nil {
		renderError(w, err.Error())
		return
	}

	defer resp.Body.Close()

	// if r.Method == http.MethodPost {
	// 	// Handle form submission
	// 	fmt.Fprintf(w,
	// 		`
	// 		<div style="padding:10px;border:1px solid green">
	// 		<h3>Registration Successful</h3>
	// 		<p>Name: %s</p>
	// 		<p>Email: %s</p>
	// 		</div>
	// 		`,
	// 		user.Name, user.Email)
	// } else {
	// 	fmt.Fprintf(w, `<p>Invalid request method. Please use POST.</p>`)
	// }
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/users")

	if resp.StatusCode != http.StatusOK {

		renderError(
			w,
			"External API returned: "+resp.Status,
		)

		return
	}

	body, err := io.ReadAll(resp.Body)

	var users []User
	err = json.Unmarshal(body, &users)
	fmt.Printf("%+v\n", users)

	fmt.Println("Number of users:", len(users))

	// fmt.Println(users[0].Name)
	// fmt.Println(users[0].Email)

	tmpl := template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/users.html",
	))

	tmpl.ExecuteTemplate(w, "content", users)

	if err != nil {
		renderError(w, err.Error())
		return
	}

	defer resp.Body.Close()
}

func renderError(w http.ResponseWriter, message string) {

	w.WriteHeader(http.StatusInternalServerError)

	tmpl := template.Must(
		template.ParseFiles(
			"templates/error.html",
		),
	)

	tmpl.Execute(w, message)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	resp, err := http.Get("https://jsonplaceholder.typicode.com/users/" + id)
	if err != nil {
		renderError(w, err.Error())
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		renderError(w, err.Error())
		return
	}

	var user User
	err = json.Unmarshal(body, &user)
	if err != nil {
		renderError(w, err.Error())
		return
	}

	tmpl := template.Must(template.ParseFiles(
		"templates/edit-user.html",
	))
	tmpl.Execute(w, user)
}

func updateHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	fmt.Println("Updating user with ID:", id)

	user := User{
		ID:    0,
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
	}
	jsonData, err := json.Marshal(user)

	fmt.Println("marshalled data:", string(jsonData))

	req, err := http.NewRequest(
		http.MethodPut,
		"https://jsonplaceholder.typicode.com/users/"+id,
		bytes.NewBuffer(jsonData),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	client := &http.Client{}

	resp, err := client.Do(req)
	body, err := io.ReadAll(resp.Body)
	fmt.Println(string(body))

	var updatedUser User
	err = json.Unmarshal(body, &updatedUser)

	tmpl := template.Must(
		template.ParseFiles(
			"templates/update-success.html",
		),
	)

	tmpl.Execute(
		w,
		updatedUser,
	)

	if err != nil {
		renderError(w, err.Error())
		return
	}

	defer resp.Body.Close()
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Println("Delete request received")

	id := r.URL.Query().Get("id")
	fmt.Println("Deleting user with ID:", id)

	req, err := http.NewRequest(
		http.MethodDelete,
		"https://jsonplaceholder.typicode.com/users/"+id,
		nil,
	)

	if err != nil {
		renderError(w, err.Error())
		return
	}

	client := &http.Client{}

	resp, err := client.Do(req)

	if err != nil {
		renderError(w, err.Error())
		return
	}

	defer resp.Body.Close()

	fmt.Println("Delete response:", resp.Status)

	w.WriteHeader(http.StatusOK)

}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/time", timeHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/edit", editHandler)
	http.HandleFunc("/update", updateHandler)
	http.HandleFunc("/delete", deleteHandler)

	log.Println("Server started & running at http://localhost:8085")

	err := http.ListenAndServe(":8085", nil)

	if err != nil {
		log.Fatal(err)
	}
}
