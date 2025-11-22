package main

import (
	"fmt"
	"os"

	"github.com/andrianggoro21/parking-app/internal/repository"
	"github.com/andrianggoro21/parking-app/internal/usecase"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: parking-app <input-file>")
		fmt.Println("Example: parking-app test/input.txt")
		os.Exit(1)
	}

	filename := os.Args[1]

	repo := repository.NewParkingRepository()

	parkingUsecase := usecase.NewParkingUsecase(repo)

	parser := usecase.NewCommandParser(parkingUsecase)

	err := parser.ParseFile(filename)
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		os.Exit(1)
	}
}
