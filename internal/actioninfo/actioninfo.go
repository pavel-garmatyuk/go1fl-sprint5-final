package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает общий интерфейс для тренировок и прогулок.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info парсит строки данных и выводит информацию о каждой активности.
func Info(dataset []string, dp DataParser) {
	if dp == nil {
		log.Println("не передан парсер данных")
		return
	}
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка парсинга %q: %v", data, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации %q: %v", data, err)
			continue
		}
		fmt.Println(info)
	}
}
