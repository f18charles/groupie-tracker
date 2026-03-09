package models

type Artist struct {
	Name string
}

func (a Artist) GetName() string {
	return a.Name
}
