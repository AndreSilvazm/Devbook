package modelos

import "time"

//USUARIO REPRESENTA UM USUARIO UTILIZANDO A REDE SOCIAL;
type Usuario struct {
	ID       uint64    `json:"id, omitempty"`
	Nome     string    `json:"nome, omitempty"`
	Email    string    `json:"email,omitempty"`
	Senha    string    `json:"senha,omitempty"`
	CreadoEm time.Time `json:"CriadoEm, omitempty"`
}
