package service

import (
	"strings"

	"Morse-Conventer/pkg/morse"
)

const letters = "АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя"

func MorseAutoConvert(text string) (string, error) {

	if strings.ContainsAny(text, ".-") && !strings.ContainsAny(text, letters) {
		return morse.ToText(text), nil

	}

	return morse.ToMorse(text), nil
}
