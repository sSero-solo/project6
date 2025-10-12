package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func TranslateMorse(str string) string {

	strTrim := strings.Trim(str, " .-")
	if strTrim == "" {
		return morse.ToText(str)
	} else {
		return morse.ToMorse(str)
	}

}
