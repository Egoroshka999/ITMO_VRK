package util

func ValidateUserBalanceChangeFields(userID *int64, delta *int64, reason *string) map[string]string {
	errors := make(map[string]string)

	if userID == nil {
		errors["user_id"] = "ID пользователя не указан"
	} else if *userID <= 0 {
		errors["user_id"] = "ID пользователя должен быть положительным"
	}

	if delta == nil {
		errors["delta"] = "Изменение баллов не указано"
	} else if *delta == 0 {
		errors["delta"] = "Изменение баллов не должно быть равно нулю"
	}

	if reason == nil {
		errors["reason"] = "Причина изменения баллов не указана"
	} else if len(*reason) < 3 || len(*reason) > 255 {
		errors["reason"] = "Причина должна содержать от 3 до 255 символов"
	}

	return errors
}
