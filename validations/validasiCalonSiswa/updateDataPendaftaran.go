package validasicalonsiswa

import "github.com/go-playground/validator/v10"

type UpdateDataPendaftaranRequest struct {
	StatusKelulusan   string `form:"status_kelulusan" binding:"omitempty"`
	CatatanVerifikasi string `form:"catatan_verifikasi" binding:"omitempty"`
}

var updateDataPendaftaranMessages = map[string]string{
	"StatusKelulusan.required": "Siswa ID wajib diisi.",
	"CatatanVerifikasi.required": "Kelas ID wajib diisi.",
}

func TranslateUpdateDataPendaftaranError(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldError := range validationErrors {
			fieldName := fieldError.Field()
			jsonKey := toSnakeCaseUpdateDataPendaftaran(fieldName)
			if msg, exists := updateDataPendaftaranMessages[jsonKey+"."+fieldError.Tag()]; exists {
				errors[jsonKey] = msg
			} else {
				errors[jsonKey] = fieldError.Error()
			}
		}
	}

	return errors
}

func toSnakeCaseUpdateDataPendaftaran(str string) string {
	var result []rune
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return string(result)
}
