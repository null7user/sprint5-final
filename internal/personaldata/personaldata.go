package personaldata

import "fmt"

// Personal хранит персональные данные пользователя.
type Personal struct {
	// Name имя пользователя
	Name string
	// Weight вес пользователя в килограммах
	Weight float64
	// Height рост пользователя в метрах
	Height float64
}

// Print выводит данные пользователя в формате:
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
