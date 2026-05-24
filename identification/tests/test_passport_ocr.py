from __future__ import annotations

from app.passport_ocr import parse_russian_passport_text


def test_parse_modern_passport_text():
    raw = """
    Паспорт выдан
    ГУ МВД РОССИИ ПО Г. САНКТ-ПЕТЕРБУРГУ
    И ЛЕНИНГРАДСКОЙ ОБЛАСТИ
    Дата выдачи 21.06.2024
    Код подразделения 780-004
    4024 787233
    Фамилия
    ДЕРЕВЯГИН
    Имя
    ЕГОР
    Отчество
    АНДРЕЕВИЧ
    Пол МУЖ.
    Дата рождения 09.05.2004
    Место рождения
    ГОР. КЫЗЫЛ РЕСП. ТЫВА РОССИЯ
    """

    result = parse_russian_passport_text(raw)

    assert result.issued_by == "ГУ МВД РОССИИ ПО Г. САНКТ-ПЕТЕРБУРГУ И ЛЕНИНГРАДСКОЙ ОБЛАСТИ"
    assert result.issue_date == "21.06.2024"
    assert result.department_code == "780-004"
    assert result.passport_series == "4024"
    assert result.passport_number == "787233"
    assert result.last_name == "ДЕРЕВЯГИН"
    assert result.first_name == "ЕГОР"
    assert result.patronymic == "АНДРЕЕВИЧ"
    assert result.gender == "МУЖ."
    assert result.birth_date == "09.05.2004"
    assert result.birth_place == "ГОР. КЫЗЫЛ РЕСП. ТЫВА РОССИЯ"


def test_parse_legacy_passport_text():
    raw = """
    Паспорт выдан
    ОТДЕЛОМ ВНУТРЕННИХ ДЕЛ ОКТРЯБРЬСКОГО ОКРУГА
    ГОРОДА АРХАНГЕЛЬСКА
    Дата выдачи 17.12.2004
    Код подразделения 292-000
    1104 000000
    Фамилия
    ИМЯРЕК
    Имя
    ЕВГЕНИЙ
    Отчество
    АЛЕКСАНДРОВИЧ
    Пол Муж.
    Дата рождения 12.09.1682
    Место рождения
    ГОР. АРХАНГЕЛЬСК
    """

    result = parse_russian_passport_text(raw)

    assert result.issued_by == "ОТДЕЛОМ ВНУТРЕННИХ ДЕЛ ОКТРЯБРЬСКОГО ОКРУГА ГОРОДА АРХАНГЕЛЬСКА"
    assert result.issue_date == "17.12.2004"
    assert result.department_code == "292-000"
    assert result.passport_series == "1104"
    assert result.passport_number == "000000"
    assert result.last_name == "ИМЯРЕК"
    assert result.first_name == "ЕВГЕНИЙ"
    assert result.patronymic == "АЛЕКСАНДРОВИЧ"
    assert result.gender == "МУЖ."
    assert result.birth_date == "12.09.1682"
    assert result.birth_place == "ГОР. АРХАНГЕЛЬСК"
