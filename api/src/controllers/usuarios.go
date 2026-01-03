package controllers

import "net/http"

func CriarUsuario(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("CRIANDO UM USUARIO"))

}

func BuscarUsuarios(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Buscando varios usuarios"))

}

func BuscarUsuario(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Buscandi UM USUARIO"))

}

func AtualizarUsuario(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Atualizqar UM USUARIO"))

}

func DeletarUsuario(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Deletar UM USUARIO"))

}
