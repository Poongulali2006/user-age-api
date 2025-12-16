package models

type User struct {
	ID   int    `jsonid`
	Name string `jsonname`
	DOB  string `jsondob`
	Age  int    `jsonage,omitempty`
}