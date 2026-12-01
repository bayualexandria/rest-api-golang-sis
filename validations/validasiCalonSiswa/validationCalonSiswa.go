package validasicalonsiswa

import (
	"unicode"

	"github.com/go-playground/validator/v10"
)

type ValidationCalonSiswa struct {
	NoRegistrasi string `form:"no_registrasi" binding:"required"`
}

var validationCalonSiswaMessages = map[string]string{
	"NoRegistrasi.required": "Calon siswa tidak diketahui.",
}

func TranslateValidationCalonSiswaError(err error) map[string]string {
	errors := make(map[string]string)
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldError := range validationErrors {
			fieldName := fieldError.Field()
			jsonKey := toSnakeCaseValidationCalonSiswa(fieldName)
			tag := fieldError.Tag()
			key := fieldName + "." + tag
			if msg, exists := validationCalonSiswaMessages[key]; exists {
				errors[jsonKey] = msg
			}
		}
	}
	return errors
}

func toSnakeCaseValidationCalonSiswa(str string) string {
	var result []rune
	for i, r := range str {
		if unicode.IsUpper(r) {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, unicode.ToLower(r))
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}
