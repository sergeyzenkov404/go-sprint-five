package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, str := range dataset {
		err := dp.Parse(str)
		if err != nil {
			log.Panicln("parsing error: ", err)
		}
		s, err := dp.ActionInfo()
		if err != nil {
			log.Panicln("info error: ", err)
		}
		fmt.Println(s)
	}
}
