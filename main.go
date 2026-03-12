package main

import (
	"github.com/labstack/echo/v4"

	"food-calculator/handler"
	"food-calculator/repository"
	"food-calculator/service"
)

func main() {

	e := echo.New()

	// Initialize dependencies
	menuRepo, err := repository.NewMenuRepository()
	if err != nil {
		e.Logger.Fatal(err)
	}

	// Initialize services
	calculatorService := service.NewCalculatorService(menuRepo)

	// Initialize handlers
	orderHandler := handler.NewOrderHandler(calculatorService)

	// Define routes
	e.POST("/calculate", orderHandler.Calculate)

	// Start the server
	e.Logger.Fatal(e.Start(":8080"))
}
