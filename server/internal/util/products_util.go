package util

import (
	"fmt"
	"strings"
)

func ValidateProductCreateFields(name, description, category, imageURL *string, requiresPrescription *bool) map[string]string {
	errors := make(map[string]string)

	if name == nil || *name == "" {
		errors["name"] = "Название не указано"
	}
	if description == nil || *description == "" {
		errors["description"] = "Описание не указано"
	}
	if category == nil || *category == "" {
		errors["category"] = "Категория не указана"
	}
	if imageURL != nil {
		if *imageURL != "" && !strings.HasPrefix(*imageURL, "http") {
			errors["image_url"] = "Неверный формат URL изображения"
		}
	} else {
		errors["image_url"] = "URL изображения не указан"
	}
	if requiresPrescription == nil {
		errors["requires_prescription"] = "Требование рецепта не указано"
	}

	return errors
}

func ValidateProductUpdateFields(id *int64, name, description, category, imageURL *string, requiresPrescription *bool) map[string]string {
	errors := ValidateProductCreateFields(name, description, category, imageURL, requiresPrescription)

	if id == nil {
		errors["id"] = "ID не указан"
	}

	return errors
}

func ValidateProductUpsertXrefs(i, j int, refKey, refValue *string) map[string]string {
	errors := make(map[string]string)

	if refKey == nil || *refKey == "" {
		errors[fmt.Sprintf("%d.refs.%d.ref_key", i, j)] = "Ключ не указан"
	}
	if refValue == nil || *refValue == "" {
		errors[fmt.Sprintf("%d.refs.%d.ref_value", i, j)] = "Значение не указано"
	}

	return errors
}

func ValidateProductUpsertFields(i int, name, description, category, imageURL *string, requiresPrescription *bool) map[string]string {
	errors := make(map[string]string)

	if name == nil || *name == "" {
		errors[fmt.Sprintf("%d.product.name", i)] = "Название не указано"
	}
	if description == nil || *description == "" {
		errors[fmt.Sprintf("%d.product.description", i)] = "Описание не указано"
	}
	if category == nil || *category == "" {
		errors[fmt.Sprintf("%d.product.category", i)] = "Категория не указана"
	}
	if imageURL != nil {
		if *imageURL != "" && !strings.HasPrefix(*imageURL, "http") {
			errors[fmt.Sprintf("%d.product.image_url", i)] = "Неверный формат URL изображения"
		}
	} else {
		errors[fmt.Sprintf("%d.product.image_url", i)] = "URL изображения не указан"
	}
	if requiresPrescription == nil {
		errors[fmt.Sprintf("%d.product.requires_prescription", i)] = "Требование рецепта не указано"
	}

	return errors
}
