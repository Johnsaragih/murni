package controllers

import (
	"encoding/json"

	"murni/config"
	"murni/models"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, 405, "Method Tidak Di Izinkan", nil)
		return
	}
	var input models.Personal
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		JSONResponse(w, 400, "Invalid JSON", nil)
		return
	}

	var p models.Personal

	sql_cmd := "SELECT pid,nama FROM personal WHERE pid = ? AND password = ? "
	err = config.DB.QueryRow(sql_cmd,
		input.PID, input.Password).Scan(&p.PID, &p.Nama)
	if err != nil {
		JSONResponse(w, 401, "Login gagal", nil)
		return
	}
	JSONResponse(w, 200, "Login Sukses", p.Nama)
}

func PersonalHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, _ := config.DB.Query("SELECT nama FROM personal")
		defer rows.Close()
		var list []string
		for rows.Next() {
			var n string
			rows.Scan(&n)
			list = append(list, n)
		}
		JSONResponse(w, 200, "Success", list)

	case http.MethodPost:
		var p models.Personal
		json.NewDecoder(r.Body).Decode(&p)
		config.DB.Exec("INSERT INTO personal(pid,nama,password)VALUES(?,?,?)", p.PID, p.Nama, p.Password)
		JSONResponse(w, 201, "Berhasil Insert", nil)
	default:
		JSONResponse(w, 405, "Method Not allowed", nil)
	}

}
