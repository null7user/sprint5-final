package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает типы, которые умеют парсить данные и формировать информацию о действиях.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info принимает слайс строк с данными и экземпляр структуры, реализующей DataParser.
// Для каждого элемента слайса выполняется парсинг и формируется информация о действии.
// Ошибки логируются, но выполнение цикла продолжается.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсим строку данных
		if err := dp.Parse(data); err != nil {
			log.Printf("Ошибка при парсинге строки '%s': %v", data, err)
			continue
		}

		// Получаем информацию о действии
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка при формировании информации для строки '%s': %v", data, err)
			continue
		}

		// Выводим информацию на экран
		fmt.Println(info)
	}
}
