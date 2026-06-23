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
			log.Println("parsing error: ", err)
			continue
		}
		s, err := dp.ActionInfo()
		if err != nil {
			log.Println("info error: ", err)
			continue
		}
		fmt.Println(s)
	}
}
