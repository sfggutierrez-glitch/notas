package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/lib/pq"
)

type Nota struct {
	ID         int    `json:"id"`
	Nombre     string `json:"nombre"`
	Asignatura string `json:"asignatura"`
	Materia    string `json:"materia"`
}

var db *sql.DB

func main() {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var err error

	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Conectado a PostgreSQL")

	// tabla con ID
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS notas (
		id SERIAL PRIMARY KEY,
		nombre TEXT,
		asignatura TEXT,
		materia TEXT
	);`)

	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/notas", handleNotas)
	http.HandleFunc("/notas/", handleNotaByID)

	fmt.Println("Servidor en http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// =====================
// CRUD GENERAL
// =====================
func handleNotas(w http.ResponseWriter, r *http.Request) {

	setCORS(w)

	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {

	case "GET":

		rows, err := db.Query("SELECT id, nombre, asignatura, materia FROM notas")
		if err != nil {
			http.Error(w, "Error GET", 500)
			return
		}
		defer rows.Close()

		var notas []Nota

		for rows.Next() {

			var n Nota
			rows.Scan(&n.ID, &n.Nombre, &n.Asignatura, &n.Materia)
			notas = append(notas, n)
		}

		json.NewEncoder(w).Encode(notas)

	case "POST":

		var n Nota
		json.NewDecoder(r.Body).Decode(&n)

		_, err := db.Exec(
			"INSERT INTO notas(nombre, asignatura, materia) VALUES ($1,$2,$3)",
			n.Nombre, n.Asignatura, n.Materia,
		)

		if err != nil {
			http.Error(w, "Error POST", 500)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"msg": "creado"})

	default:
		http.Error(w, "Método no permitido", 405)
	}
}

// =====================
// UPDATE + DELETE
// =====================
func handleNotaByID(w http.ResponseWriter, r *http.Request) {

	setCORS(w)

	if r.Method == "OPTIONS" {
		return
	}

	idStr := r.URL.Path[len("/notas/"):]
	id, _ := strconv.Atoi(idStr)

	switch r.Method {

	case "PUT":

		var n Nota
		json.NewDecoder(r.Body).Decode(&n)

		_, err := db.Exec(
			"UPDATE notas SET nombre=$1, asignatura=$2, materia=$3 WHERE id=$4",
			n.Nombre, n.Asignatura, n.Materia, id,
		)

		if err != nil {
			http.Error(w, "Error PUT", 500)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"msg": "actualizado"})

	case "DELETE":

		_, err := db.Exec("DELETE FROM notas WHERE id=$1", id)

		if err != nil {
			http.Error(w, "Error DELETE", 500)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"msg": "eliminado"})
	}
}

// =====================
// CORS
// =====================
func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
}
