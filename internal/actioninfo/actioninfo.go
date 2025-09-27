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
	for _, val := range dataset {
		err := dp.Parse(val)

		if err != nil {
			log.Printf("parse error: %v", err)
			continue
		}

		actionInfoResult, err := dp.ActionInfo()

		if err != nil {
			log.Printf("training info error: %v", err)
			continue
		}

		fmt.Println(actionInfoResult)
	}
}
