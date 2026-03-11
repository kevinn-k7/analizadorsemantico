package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"unicode"
)

type Resultado struct {
	Codigo  string
	Valido  bool
	Mensaje string
	Proceso []string
}


// ANALISIS SEMANTICO


func analizarFor(codigo string) Resultado {

	res := Resultado{Codigo: codigo}
	proceso := []string{}

	i := 0

	// verificar "for"
	if !strings.HasPrefix(codigo, "for") {
		proceso = append(proceso, "Error: se esperaba 'for'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Token 'for' detectado correctamente")
	i += 3

	// verificar (
	if codigo[i] != '(' {
		proceso = append(proceso, "Error: se esperaba '('")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Token '(' detectado correctamente")
	i++

	// variable i
	if codigo[i] != 'i' {
		proceso = append(proceso, "Error: se esperaba variable 'i'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Variable 'i' detectada")
	i++

	// =
	if codigo[i] != '=' {
		proceso = append(proceso, "Error: se esperaba '='")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Operador '=' detectado")
	i++

	// número entero
	if !unicode.IsDigit(rune(codigo[i])) {
		proceso = append(proceso, "Error semántico: se esperaba número entero y se encontró '"+string(codigo[i])+"'")
		res.Valido = false
		res.Mensaje = "Error semántico: inicialización incorrecta"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Número entero detectado: "+string(codigo[i]))

	for i < len(codigo) && unicode.IsDigit(rune(codigo[i])) {
		i++
	}

	// ;
	if codigo[i] != ';' {
		proceso = append(proceso, "Error: se esperaba ';'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Separador ';' detectado")
	i++

	// i
	if codigo[i] != 'i' {
		proceso = append(proceso, "Error: se esperaba variable 'i'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Variable 'i' detectada en condición")
	i++

	// <
	if codigo[i] != '<' {
		proceso = append(proceso, "Error: se esperaba operador '<'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Operador '<' detectado")
	i++

	// número
	if !unicode.IsDigit(rune(codigo[i])) {
		proceso = append(proceso, "Error: se esperaba número en condición")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Número detectado en condición")

	for i < len(codigo) && unicode.IsDigit(rune(codigo[i])) {
		i++
	}

	// ;
	if codigo[i] != ';' {
		proceso = append(proceso, "Error: se esperaba ';'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Separador ';' detectado")
	i++

	// i
	if codigo[i] != 'i' {
		proceso = append(proceso, "Error: se esperaba variable 'i'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Variable 'i' detectada en incremento")
	i++

	// ++
	if codigo[i] != '+' || codigo[i+1] != '+' {
		proceso = append(proceso, "Error: se esperaba '++'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Operador incremento '++' detectado")
	i += 2

	// )
	if codigo[i] != ')' {
		proceso = append(proceso, "Error: se esperaba ')'")
		res.Valido = false
		res.Mensaje = "Error sintáctico"
		res.Proceso = proceso
		return res
	}

	proceso = append(proceso, "Token ')' detectado correctamente")

	res.Valido = true
	res.Mensaje = "Sentencia for válida"
	res.Proceso = proceso

	return res
}


// SERVIDOR WEB


func handler(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("index.html"))

	if r.Method == http.MethodPost {

		codigo := r.FormValue("codigo")

		resultado := analizarFor(codigo)

		tmpl.Execute(w, resultado)
		return
	}

	tmpl.Execute(w, nil)
}

func main() {

	http.HandleFunc("/", handler)

	fmt.Println("Servidor en http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}