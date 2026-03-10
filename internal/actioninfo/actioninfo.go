package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err, "парсинг элемента", i, `"`+data+`"`)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err, "инфо из строки", `"`+data+`"`)
			continue
		}
		fmt.Println(info)
	}
}
