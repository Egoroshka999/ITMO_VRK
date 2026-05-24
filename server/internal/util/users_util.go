package util

import (
	"regexp"
)

func ValidatePhone(phone string) bool {
	re := regexp.MustCompile(`^[1-9][0-9]{4,19}$`)
	return re.MatchString(phone)
}

func ValidateEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

func ValidateUserRegisterFields(name, phone, email, password *string) map[string]string {
	errors := make(map[string]string)

	if name == nil {
		errors["name"] = "Имя не указано"
	} else if len(*name) < 2 || len(*name) > 100 {
		errors["name"] = "Имя должно содержать от 2 до 100 символов"
	}
	if phone == nil {
		errors["phone"] = "Телефон не указан"
	} else if !ValidatePhone(*phone) {
		errors["phone"] = "Телефон должен быть указан в формате 71234567890"
	}
	if email == nil {
		errors["email"] = "Email не указан"
	} else if !ValidateEmail(*email) {
		errors["email"] = "Email должен быть указан в формате user@example.com"
	}
	if password == nil {
		errors["password"] = "Пароль не указан"
	} else if len(*password) < 8 || len(*password) > 100 {
		errors["password"] = "Пароль должен содержать от 8 до 100 символов"
	}

	return errors
}

func ValidateUserLoginFields(login, password *string) map[string]string {
	errors := make(map[string]string)

	if login == nil {
		errors["login"] = "Логин не указан"
	}
	if password == nil {
		errors["password"] = "Пароль не указан"
	}

	return errors
}

func ValidateUserProfileUpdateFields(name, phone, email *string) map[string]string {
	errors := make(map[string]string)

	if name == nil {
		errors["name"] = "Имя не указано"
	} else if len(*name) < 2 || len(*name) > 100 {
		errors["name"] = "Имя должно содержать от 2 до 100 символов"
	}

	if phone == nil {
		errors["phone"] = "Телефон не указан"
	} else if !ValidatePhone(*phone) {
		errors["phone"] = "Телефон должен быть указан в формате 71234567890"
	}

	if email == nil {
		errors["email"] = "Email не указан"
	} else if !ValidateEmail(*email) {
		errors["email"] = "Email должен быть указан в формате user@example.com"
	}

	return errors
}

func ValidateUserPasswordChangeFields(currentPassword, newPassword *string) map[string]string {
	errors := make(map[string]string)

	if currentPassword == nil {
		errors["current_password"] = "Текущий пароль не указан"
	}
	if newPassword == nil {
		errors["new_password"] = "Новый пароль не указан"
	} else if len(*newPassword) < 8 || len(*newPassword) > 100 {
		errors["new_password"] = "Пароль должен содержать от 8 до 100 символов"
	}
	if currentPassword != nil && newPassword != nil && *currentPassword == *newPassword {
		errors["new_password"] = "Новый пароль должен отличаться от текущего"
	}

	return errors
}
