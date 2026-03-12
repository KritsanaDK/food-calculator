package handler

import (
	"food-calculator/models"
	"food-calculator/service"
	"net/http"

	"github.com/labstack/echo/v4"
)

type orderHandler struct {
	calculatorService service.ICalculatorService
}

func NewOrderHandler(calculatorService service.ICalculatorService) *orderHandler {
	return &orderHandler{calculatorService: calculatorService}
}

func (h *orderHandler) Calculate(c echo.Context) error {

	req := new(models.OrderRequest)

	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, "invalid request")
	}

	total, err := h.calculatorService.Calculate(req.Items, req.IsMember)

	if err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]float64{
		"total": total,
	})
}
