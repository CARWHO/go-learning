package main

import (
	"os"
	"text/template"
)

func main() {
	t1 := template.New("t1")
	// t1, err := t1.Parse("Value is {{.}\n}")
	// if err != nil {
	// 	panic("Problem!")
	// }

	t1 = template.Must(t1.Parse("Text: {{.}}\n"))
	t1.Execute(os.Stdout, "Hello World")

	create := func(name, t string) *template.Template {
		return template.Must(template.New(name).Parse(t))
	}

	t2 := create("t3", "Name: {{.Name}}\n")
	t2.Execute(os.Stdout, struct {
		Name string
	}{Name: "James"})
}
