package service

import (
	"errors"
	"fmt"
	"food-calculator/repository"
	"math"
)

const bundleDiscount = 0.05
const memberDiscount = 0.10

var (
	ErrInvalidItem     = errors.New("invalid item")
	ErrInvalidQuantity = errors.New("invalid quantity")
	ErrEmptyOrder      = errors.New("order must include at least one item")
)

type ICalculatorService interface {
	Calculate(order map[string]int, isMember bool) (float64, error)
}

type calculatorService struct {
	menuRepo repository.IMenuRepository
}

func NewCalculatorService(menuRepo repository.IMenuRepository) *calculatorService {
	return &calculatorService{
		menuRepo: menuRepo,
	}
}

func (s *calculatorService) Calculate(order map[string]int, isMember bool) (float64, error) {
	if len(order) == 0 {
		return 0, ErrEmptyOrder
	}

	total := 0.0

	for item, qty := range order {
		if qty <= 0 {
			return 0, fmt.Errorf("%w: %s", ErrInvalidQuantity, item)
		}

		price, ok := s.menuRepo.GetPrice(item)
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrInvalidItem, item)
		}

		if s.menuRepo.IsBundleItem(item) {

			pairs := qty / 2
			remainder := qty % 2

			pairPrice := price * 2
			discountPair := pairPrice * (1 - bundleDiscount)

			total += float64(pairs) * discountPair
			total += float64(remainder) * price

		} else {

			total += float64(qty) * price
		}
	}

	if isMember {
		total = total * (1 - memberDiscount)
	}

	return math.Round(total*100) / 100, nil
}
