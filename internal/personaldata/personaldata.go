package personaldata

import (
	"fmt"
)

// Personal — персональные данные пользователя.
type Personal struct {
	Name   string
	Weight float64 // вес в кг
	Height float64 // рост в метрах
}

// Print выводит персональные данные пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
