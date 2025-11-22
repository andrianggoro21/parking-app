package usecase

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CommandParser struct {
	usecase *ParkingUsecase
}

func NewCommandParser(usecase *ParkingUsecase) *CommandParser {
	return &CommandParser{
		usecase: usecase,
	}
}

func (p *CommandParser) ParseFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		output := p.ExecuteCommand(line)
		fmt.Println(output)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	return nil
}

func (p *CommandParser) ExecuteCommand(command string) string {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return "Error: empty command"
	}

	cmd := parts[0]

	switch cmd {
	case "create_parking_lot":
		if len(parts) != 2 {
			return "Error: create_parking_lot requires capacity argument"
		}
		capacity, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Error: capacity must be a number"
		}
		return p.usecase.CreateParkingLot(capacity)

	case "park":
		if len(parts) != 2 {
			return "Error: park requires car number argument"
		}
		return p.usecase.Park(parts[1])

	case "leave":
		if len(parts) != 3 {
			return "Error: leave requires car number and hours arguments"
		}
		hours, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Error: hours must be a number"
		}
		return p.usecase.Leave(parts[1], hours)

	case "status":
		return p.usecase.Status()

	default:
		return fmt.Sprintf("Error: unknown command '%s'", cmd)
	}
}
