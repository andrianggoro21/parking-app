# Parking App

A parking lot management system built with Golang.

## Description

Automated ticketing system for parking lot management that handles:
- Car parking allocation (nearest to entry)
- Parking charge calculation
- Parking slot status tracking

## Requirements

- Go 1.21 or higher

## Installation

```bash
git clone <repository-url>
cd parking-app
go mod download
```

## Usage

```bash
go run cmd/main.go <input-file>
```

Example:
```bash
go run cmd/main.go test/input.txt
```

## Commands

- `create_parking_lot {capacity}` - Create parking lot with specified capacity
- `park {car_number}` - Park a car
- `leave {car_number} {hours}` - Remove car and calculate charges
- `status` - Display current parking status

## Parking Charges

- $10 for first 2 hours
- $10 for every additional hour

## Project Structure

```
parking-app/
├── cmd/              # Application entry point
├── internal/
│   ├── domain/       # Domain models
│   ├── usecase/      # Business logic
│   └── repository/   # Data management
├── pkg/
│   └── calculator/   # Utility functions
├── test/             # Test files
└── docs/             # Documentation
```

## Author

Built for VocaGame Technical Test
