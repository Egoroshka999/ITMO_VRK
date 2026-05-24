package util

func ValidatePharmacyCreateFields(name, city, address *string) map[string]string {
	errors := make(map[string]string)

	if name == nil {
		errors["name"] = "Название не указано"
	} else if len(*name) < 2 || len(*name) > 100 {
		errors["name"] = "Название должно содержать от 2 до 100 символов"
	}
	if city == nil {
		errors["city"] = "Город не указан"
	} else if len(*city) < 2 || len(*city) > 100 {
		errors["city"] = "Город должен содержать от 2 до 100 символов"
	}
	if address == nil {
		errors["address"] = "Адрес не указан"
	} else if len(*address) < 2 || len(*address) > 100 {
		errors["address"] = "Адрес должен содержать от 2 до 100 символов"
	}

	return errors
}

func ValidatePharmacyUpdateFields(id *int64, name, city, address *string) map[string]string {
	errors := ValidatePharmacyCreateFields(name, city, address)

	if id == nil {
		errors["id"] = "ID не указан"
	}

	return errors
}
