package main

import (
	"fmt"
	"os"

	"legal-agency/backend/internal/auth"
)

func main() {
	pw := "Demo2026!"
	if len(os.Args) > 1 {
		pw = os.Args[1]
	}
	h, err := auth.HashPassword(pw)
	if err != nil {
		panic(err)
	}
	fmt.Println(h)
}
