package main

import (
	"database/sql"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"log"
	"regexp"

	_ "github.com/lib/pq"
)

const connStr = "user=postgres password=123123 dbname=tododb sslmode=disable"

var IsLetter = regexp.MustCompile(`^[a-zA-Z]+$`).MatchString

var userId int = 0

var db, err = sql.Open("postgres", connStr)

var a = app.New()
var w = a.NewWindow("Моё первое приложение")

func showTodos() []Todo {
	// TODO: list of todos
	rows, err := db.Query("SELECT * FROM todos WHERE userid = $1", userId)

	if err != nil {
		log.Fatal(err)
	}

	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var todo Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.IsCompleted, &todo.UserID)
		if err != nil {
			log.Fatal(err)
		}
		todos = append(todos, todo)
	}

	return todos
}

func register(name string, email string, password string, db *sql.DB) {
	_, err := db.Query("INSERT INTO users (name, email, password) VALUES ($1, $2, $3);", name, email, password)

	if err != nil {
		log.Fatal(err)
	}
}

func login(login string, password string, db *sql.DB) {
	if IsLetter(login) == true {
		// select by login
		err := db.QueryRow("SELECT id FROM users WHERE name = $1 AND password = $2;", login, password).Scan(&userId)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(userId)
	} else {
		// select by email

		err := db.QueryRow("SELECT id FROM users WHERE email = $1 AND password = $2;", login, password).Scan(&userId)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(userId)
	}
}

func addTodo(title string, description string, isCompleted bool, db *sql.DB) {
	_, err := db.Query("INSERT INTO todos (title, description, iscompleted, userid) VALUES ($1, $2, $3, $4);", title, description, isCompleted, userId)
	if err != nil {
		log.Fatal(err)
	}
}

func showTodoPage() {
	if userId == 0 {
		loginPage()
	} else {
		noTasksLabel := widget.NewLabel("No tasks found")
		list := widget.NewList(
			func() int {
				todos := showTodos()
				return len(todos)
			},
			func() fyne.CanvasObject {
				return widget.NewLabel("") // Замените на виджет, который отображает Todo
			},
			func(id widget.ListItemID, item fyne.CanvasObject) {
				todos := showTodos()
				todo := todos[id]
				if label, ok := item.(*widget.Label); ok {
					label.SetText(fmt.Sprintf("Title: %s, Description: %s", todo.Title, todo.Description))
				}
			},
		)

		if len(showTodos()) != 0 {
			noTasksLabel.Hide()
		} else {
			list.Hide()
		}

		w.SetContent(container.NewVBox(
			noTasksLabel,
			list,
		))
	}
}

func addTodoPage() {
	if userId == 0 {
		loginPage()
	} else {
		title := widget.NewEntry()
		description := widget.NewEntry()

		form := widget.NewForm(
			widget.NewFormItem("title", title),
			widget.NewFormItem("description", description),
		)

		addTodoBtn := widget.NewButton("Add", func() {
			addTodo(title.Text, description.Text, false, db)
		})

		backBtn := widget.NewButton("Back", func() {
			mainPage()
		})

		w.SetContent(container.NewVBox(
			form,
			addTodoBtn,
			backBtn,
		))
	}
}

func loginPage() {
	name := widget.NewEntry()
	password := widget.NewPasswordEntry()

	form := widget.NewForm(
		widget.NewFormItem("Login or Email", name),
		widget.NewFormItem("password", password),
	)

	loginBtn := widget.NewButton("Login", func() {
		login(name.Text, password.Text, db)
		mainPage()
	})

	backBtn := widget.NewButton("Back", func() {
		mainPage()
	})

	w.SetContent(container.NewVBox(
		form,
		loginBtn,
		backBtn,
	))
}

func registerPage() {
	name := widget.NewEntry()
	email := widget.NewEntry()
	password := widget.NewPasswordEntry()

	form := widget.NewForm(
		widget.NewFormItem("Login", name),
		widget.NewFormItem("Email", email),
		widget.NewFormItem("password", password),
	)

	loginBtn := widget.NewButton("Login", func() {
		register(name.Text, email.Text, password.Text, db)
	})

	backBtn := widget.NewButton("Back", func() {
		mainPage()
	})

	w.SetContent(container.NewVBox(
		form,
		loginBtn,
		backBtn,
	))
}

func mainPage() {
	label := widget.NewLabel("Hello, World!")

	registerBtn := widget.NewButton("Register", func() {
		registerPage()
	})

	loginBtn := widget.NewButton("Login", func() {
		loginPage()
	})

	addTodoBtn := widget.NewButton("Add", func() {
		addTodoPage()
	})

	showTodoBtn := widget.NewButton("Show", func() {
		showTodoPage()
	})

	w.SetContent(container.NewVBox(
		label,
		registerBtn,
		loginBtn,
		addTodoBtn,
		showTodoBtn,
	))
}

func main() {
	_, err = db.Query("CREATE TABLE IF NOT EXISTS users (Id SERIAL PRIMARY KEY, name VARCHAR(25), email VARCHAR(25), password VARCHAR(25));")
	_, err = db.Query("CREATE TABLE IF NOT EXISTS todos (Id SERIAL PRIMARY KEY, title VARCHAR(150), description VARCHAR(300), isCompleted boolean, userId INTEGER REFERENCES users (Id));")

	if err != nil {
		log.Fatal(err)
	}

	mainPage()

	w.ShowAndRun()
}
