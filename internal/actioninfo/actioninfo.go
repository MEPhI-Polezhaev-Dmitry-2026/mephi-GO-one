package actioninfo

import (
	"fmt"
	"log"
	"strings"
)

// DataParser разбирает запись об активности и формирует отчёт по ней.
type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Info выводит отчёт для каждой корректной записи и журналирует ошибки.
func Info(dataset []string, dp DataParser) {
	for _, record := range dataset {
		if err := dp.Parse(record); err != nil {
			log.Printf("разбор записи %q: %v", record, err)
			continue
		}

		report, err := dp.ActionInfo()
		if err != nil {
			log.Printf("отчёт по записи %q: %v", record, err)
			continue
		}
		fmt.Println(strings.TrimSuffix(report, "\n"))
	}
}
