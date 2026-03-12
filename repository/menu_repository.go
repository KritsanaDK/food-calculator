package repository

type IMenuRepository interface {
	GetPrice(item string) (float64, bool)
	IsBundleItem(item string) bool
}
type menuRepository struct {
}

func NewMenuRepository() (IMenuRepository, error) {
	return &menuRepository{}, nil
}

var menu = map[string]float64{
	"RED":    50,
	"GREEN":  40,
	"BLUE":   30,
	"YELLOW": 50,
	"PINK":   80,
	"PURPLE": 90,
	"ORANGE": 120,
}

var bundleItems = map[string]bool{
	"GREEN":  true,
	"PINK":   true,
	"ORANGE": true,
}

func (r *menuRepository) GetPrice(item string) (float64, bool) {
	price, ok := menu[item]
	return price, ok
}

func (r *menuRepository) IsBundleItem(item string) bool {
	return bundleItems[item]
}
