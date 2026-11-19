package main

import (
	"github.com/criptycpizza7/habit-tracker/http/internal/web"
)

func main() {
	server := &web.Server{}
	server.BuildServer()
	if err := server.RunServer(); err != nil {
		panic(err)
	}
}
