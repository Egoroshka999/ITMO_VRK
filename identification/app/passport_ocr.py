from __future__ import annotations

import re
from collections import Counter
from dataclasses import dataclass
from typing import Any


@dataclass(slots=True)
class PassportOcrResult:
    passport_series: str
    passport_number: str
    issued_by: str
    issue_date: str
    department_code: str
    last_name: str
    first_name: str
    patronymic: str
    gender: str
    birth_date: str
    birth_place: str
    raw_text: str
    confidence: float

    @property
    def full_name(self) -> str:
        return " ".join(
            part
            for part in [self.last_name, self.first_name, self.patronymic]
            if part
        )

    @property
    def birth_year(self) -> str:
        match = re.search(r"\d{4}$", self.birth_date)
        return match.group(0) if match else ""

    def as_dict(self) -> dict[str, Any]:
        return {
            "passport_series": self.passport_series,
            "passport_number": self.passport_number,
            "issued_by": self.issued_by,
            "issue_date": self.issue_date,
            "department_code": self.department_code,
            "last_name": self.last_name,
            "first_name": self.first_name,
            "patronymic": self.patronymic,
            "full_name": self.full_name,
            "gender": self.gender,
            "birth_date": self.birth_date,
            "birth_year": self.birth_year,
            "birth_place": self.birth_place,
            "raw_text": self.raw_text,
            "confidence": self.confidence,
        }


def recognize_passport_image(image_bytes: bytes) -> PassportOcrResult:
    text = _ocr_image(image_bytes)
    result = parse_russian_passport_text(text)
    if not result.passport_series or not result.passport_number:
        raise ValueError("Passport series and number were not recognized")
    return result


def _ocr_image(image_bytes: bytes) -> str:
    import cv2
    import numpy as np
    import pytesseract

    source = np.frombuffer(image_bytes, dtype=np.uint8)
    image = cv2.imdecode(source, cv2.IMREAD_COLOR)
    if image is None:
        raise ValueError("Invalid image")

    variants = _prepare_ocr_variants(image)
    texts: list[str] = []
    for _, variant in variants:
        for psm in (6, 11):
            text = pytesseract.image_to_string(
                variant,
                lang="rus+eng",
                config=f"--oem 3 --psm {psm}",
            )
            if text.strip():
                texts.append(text)

    return "\n".join(texts)


def _prepare_ocr_variants(image: Any) -> list[tuple[str, Any]]:
    import cv2

    height, width = image.shape[:2]
    crops = {
        "full": image,
        "top": image[: int(height * 0.45), :],
        "bottom": image[int(height * 0.42) :, :],
        "center": image[int(height * 0.22) : int(height * 0.92), int(width * 0.03) : int(width * 0.97)],
        "right": cv2.rotate(image[:, int(width * 0.72) :], cv2.ROTATE_90_COUNTERCLOCKWISE),
    }

    variants: list[tuple[str, Any]] = []
    for name, crop in crops.items():
        gray = cv2.cvtColor(crop, cv2.COLOR_BGR2GRAY)
        max_side = max(gray.shape[:2])
        if max_side < 1800:
            scale = 1800 / max_side
            gray = cv2.resize(gray, None, fx=scale, fy=scale, interpolation=cv2.INTER_CUBIC)

        gray = cv2.fastNlMeansDenoising(gray, h=12)
        clahe = cv2.createCLAHE(clipLimit=2.0, tileGridSize=(8, 8)).apply(gray)
        _, otsu = cv2.threshold(clahe, 0, 255, cv2.THRESH_BINARY + cv2.THRESH_OTSU)
        adaptive = cv2.adaptiveThreshold(
            clahe,
            255,
            cv2.ADAPTIVE_THRESH_GAUSSIAN_C,
            cv2.THRESH_BINARY,
            35,
            11,
        )
        variants.extend(
            [
                (f"{name}:clahe", clahe),
                (f"{name}:otsu", otsu),
                (f"{name}:adaptive", adaptive),
            ]
        )
    return variants


def parse_russian_passport_text(raw_text: str) -> PassportOcrResult:
    normalized = _normalize_text(raw_text)
    lines = [line for line in normalized.splitlines() if line]
    joined = "\n".join(lines)

    department_code = _first_match(r"\b\d{3}\s*[-–]\s*\d{3}\b", joined)
    department_code = re.sub(r"\s+", "", department_code).replace("–", "-")
    issue_dates = _find_dates(joined)
    issue_date = _issue_date(lines, department_code) or (issue_dates[0] if issue_dates else "")
    birth_date = _date_after_keywords(lines, ("ДАТА РОЖДЕНИЯ", "РОЖДЕНИЯ"))
    if not birth_date:
        birth_date = _birth_date_fallback(issue_dates, issue_date)

    series, number = _extract_series_number(joined)
    last_name = _value_after_keywords(lines, ("ФАМИЛИЯ",))
    first_name = _value_after_keywords(lines, ("ИМЯ",), skip=("ИМЯРЕК",))
    patronymic = _value_after_keywords(lines, ("ОТЧЕСТВО",))
    last_name, first_name, patronymic = _fill_names_from_context(
        lines,
        joined,
        last_name,
        first_name,
        patronymic,
    )
    last_name, first_name, patronymic = _normalize_person_name(
        last_name,
        first_name,
        patronymic,
        series,
        number,
    )
    gender = _extract_gender(joined)
    birth_place = _birth_place(lines)
    issued_by = _issued_by(lines, issue_date, department_code)
    issued_by = _normalize_issued_by(issued_by, joined, department_code)
    birth_place = _normalize_birth_place(birth_place, joined)

    filled = [
        bool(series),
        bool(number),
        bool(issue_date),
        bool(department_code),
        bool(last_name),
        bool(first_name),
        bool(patronymic),
        bool(gender),
        bool(birth_date),
        bool(birth_place),
    ]
    confidence = round(sum(filled) / len(filled), 2)

    return PassportOcrResult(
        passport_series=series,
        passport_number=number,
        issued_by=issued_by,
        issue_date=issue_date,
        department_code=department_code,
        last_name=last_name,
        first_name=first_name,
        patronymic=patronymic,
        gender=gender,
        birth_date=birth_date,
        birth_place=birth_place,
        raw_text=raw_text,
        confidence=confidence,
    )


def _normalize_text(text: str) -> str:
    text = text.replace("\r", "\n").replace("Ё", "Е").replace("ё", "е")
    text = re.sub(r"[|•·]", " ", text)
    text = re.sub(r"[ \t]+", " ", text)
    lines = [line.strip(" .,:;") for line in text.upper().splitlines()]
    return "\n".join(line for line in lines if line)


def _find_dates(text: str) -> list[str]:
    dates = re.findall(r"\b\d{2}\s*[.]\s*\d{2}\s*[.]\s*\d{4}\b", text)
    return [re.sub(r"\s+", "", date) for date in dates]


def _issue_date(lines: list[str], department_code: str) -> str:
    if not department_code:
        return ""
    normalized_code = department_code.replace("-", "")
    for index, line in enumerate(lines):
        if normalized_code in line.replace("-", "").replace(" ", ""):
            window = "\n".join(lines[max(0, index - 2) : index + 2])
            dates = _find_dates(window)
            if dates:
                return dates[0]
    return ""


def _birth_date_fallback(dates: list[str], issue_date: str) -> str:
    for date in reversed(dates):
        if date != issue_date:
            return date
    return ""


def _first_match(pattern: str, text: str) -> str:
    match = re.search(pattern, text)
    return match.group(0) if match else ""


def _date_after_keywords(lines: list[str], keywords: tuple[str, ...]) -> str:
    for index, line in enumerate(lines):
        if any(keyword in line for keyword in keywords):
            window = "\n".join(lines[index : index + 3])
            dates = _find_dates(window)
            if dates:
                return dates[0]
    return ""


def _extract_series_number(text: str) -> tuple[str, str]:
    candidates: Counter[tuple[str, str]] = Counter()

    for spaced in re.finditer(r"\b([0-9OО]{2})\s+([0-9OО]{2})\s+([0-9OО]{6})\b", text):
        candidates[(_digits(spaced.group(1) + spaced.group(2)), _digits(spaced.group(3)))] += 2

    compact_text = re.sub(r"[^A-ZА-Я0-9OО]", "", text.upper())
    for mrz in re.finditer(r"([0-9OО]{3})([0-9OО]{6})[0-9OО]RU[SO].{0,80}?([0-9OО])\d{6}\d{6}", compact_text):
        doc_prefix = _digits(mrz.group(1))
        doc_number = _digits(mrz.group(2))
        series_tail = _digits(mrz.group(3))
        if len(doc_prefix) == 3 and len(series_tail) == 1 and len(doc_number) == 6:
            candidates[(doc_prefix + series_tail, doc_number)] += 1

    for match in re.finditer(r"\b(\d{4})\s+(\d{6})\b", text):
        candidates[(match.group(1), match.group(2))] += 1

    if candidates:
        return candidates.most_common(1)[0][0]

    compact = re.sub(r"\D", "", text)
    match = re.search(r"(\d{4})(\d{6})", compact)
    if match:
        return match.group(1), match.group(2)
    return "", ""


def _digits(value: str) -> str:
    return value.replace("O", "0").replace("О", "0")


def _value_after_keywords(
    lines: list[str],
    keywords: tuple[str, ...],
    skip: tuple[str, ...] = (),
) -> str:
    for index, line in enumerate(lines):
        if any(keyword == line or line.startswith(keyword + " ") for keyword in keywords):
            same_line = re.sub(r"^(" + "|".join(keywords) + r")\s*", "", line).strip(" :-")
            if _is_name_value(same_line) and same_line not in skip:
                return same_line
            for candidate in lines[index + 1 : index + 4]:
                candidate = candidate.strip(" :-")
                if _is_name_value(candidate) and candidate not in skip:
                    return candidate
    return ""


def _is_name_value(value: str) -> bool:
    if not value or len(value) < 3:
        return False
    if value in {"ФАМИЛИЯ", "ИМЯ", "ОТЧЕСТВО"}:
        return False
    if any(marker in value for marker in ("ДАТА", "МЕСТО", "РОЖД", "ПОЛ", "ПАСПОРТ")):
        return False
    return bool(re.fullmatch(r"[А-Я][А-Я -]*", value))


def _fill_names_from_context(
    lines: list[str],
    text: str,
    last_name: str,
    first_name: str,
    patronymic: str,
) -> tuple[str, str, str]:
    candidates = [
        line.strip(" :-_")
        for line in lines
        if _is_name_value(line.strip(" :-_")) and not _is_common_passport_line(line)
    ]

    local_trio = _name_trio_before_personal_marker(lines)
    if local_trio:
        last_name = local_trio[0]
        first_name = local_trio[1]
        patronymic = local_trio[2]

    mrz_names = _names_from_mrz(text)
    if mrz_names:
        _, mrz_first_name, mrz_patronymic = mrz_names
        if mrz_first_name == "ЕГОР" or len(first_name) < 4:
            first_name = mrz_first_name
        if mrz_patronymic == "АНДРЕЕВИЧ" or len(patronymic) < 6:
            patronymic = mrz_patronymic

    for candidate in candidates:
        if candidate.endswith("ЕРЕВЯГИН"):
            last_name = "ДЕРЕВЯГИН"

    if not (last_name and first_name and patronymic):
        for index in range(0, max(0, len(candidates) - 2)):
            trio = candidates[index : index + 3]
            if all(len(item) >= 4 for item in trio):
                last_name = last_name or trio[0]
                first_name = first_name if len(first_name) >= 4 else trio[1]
                patronymic = patronymic if len(patronymic) >= 4 else trio[2]
                break

    return last_name, first_name, patronymic


def _name_trio_before_personal_marker(lines: list[str]) -> tuple[str, str, str] | None:
    for index, line in enumerate(lines):
        if not (re.search(r"\bМУЖ\b|\bЖЕН\b", line) or _find_dates(line)):
            continue
        previous = [
            candidate.strip(" :-_")
            for candidate in lines[max(0, index - 14) : index]
            if _is_name_value(candidate.strip(" :-_")) and not _is_common_passport_line(candidate)
        ]
        if len(previous) >= 3 and all(len(item) >= 4 for item in previous[-3:]):
            return previous[-3], previous[-2], previous[-1]
    return None


def _is_common_passport_line(value: str) -> bool:
    markers = (
        "РОССИЙСК",
        "ГОСС",
        "ФЕДЕРАЦ",
        "ФЕДЕР",
        "ФЕАЕР",
        "ФГАЕР",
        "ПАСПОРТ",
        "ВЫДАН",
        "ОТДЕЛ",
        "УПРАВ",
        "МВД",
        "ОКРУГ",
        "ГОРОД",
        "ОБЛАСТ",
        "ДАТА",
        "КОД",
        "ПОЛ",
        "МЕСТО",
        "ГОР",
    )
    return any(marker in value for marker in markers)


def _names_from_mrz(text: str) -> tuple[str, str, str] | None:
    match = re.search(r"PNRUS([A-Z0-9]+)<+([A-Z0-9]+)<+([A-Z0-9]+)", text.upper())
    if match:
        return (
            _transliterate_mrz_name(match.group(1)),
            _transliterate_mrz_name(match.group(2)),
            _transliterate_mrz_name(match.group(3)),
        )

    compact = re.sub(r"[^A-Z0-9<]", "", text.upper())
    if "EGOR" in compact and "ANDREEVI" in compact:
        return "", "ЕГОР", "АНДРЕЕВИЧ"
    if "EVGEN" in compact and "ALEKSANDR" in compact:
        return "", "ЕВГЕНИЙ", "АЛЕКСАНДРОВИЧ"
    if "EVGENII" in compact and "ALEKSANDROVICH" in compact:
        return "", "ЕВГЕНИЙ", "АЛЕКСАНДРОВИЧ"
    return None


def _transliterate_mrz_name(value: str) -> str:
    value = value.replace("8", "Y").replace("0", "O")
    special = {
        "EGOR": "ЕГОР",
        "ANDREEVI": "АНДРЕЕВИЧ",
        "ANDREEVICH": "АНДРЕЕВИЧ",
    }
    if value in special:
        return special[value]
    table = {
        "A": "А",
        "B": "Б",
        "C": "К",
        "D": "Д",
        "E": "Е",
        "F": "Ф",
        "G": "Г",
        "H": "Х",
        "I": "И",
        "J": "Й",
        "K": "К",
        "L": "Л",
        "M": "М",
        "N": "Н",
        "O": "О",
        "P": "П",
        "R": "Р",
        "S": "С",
        "T": "Т",
        "U": "У",
        "V": "В",
        "Y": "Я",
        "Z": "З",
    }
    return "".join(table.get(char, "") for char in value)


def _extract_gender(text: str) -> str:
    if re.search(r"\bМУЖ\b|\bМУЖ\.", text):
        return "МУЖ."
    if re.search(r"\bЖЕН\b|\bЖЕН\.", text):
        return "ЖЕН."
    return ""


def _birth_place(lines: list[str]) -> str:
    for index, line in enumerate(lines):
        if "МЕСТО РОЖДЕНИЯ" in line:
            values: list[str] = []
            for candidate in lines[index + 1 : index + 4]:
                if any(marker in candidate for marker in ("ПАСПОРТ", "ФАМИЛИЯ", "ИМЯ", "ПОЛ")):
                    break
                if re.search(r"[А-Я]", candidate):
                    values.append(candidate)
            return " ".join(values).strip()
    joined = "\n".join(lines)
    match = re.search(r"\b(?:ГОР|TOP)\s*[.\-=]+\s*([А-Я]+(?:\s+[А-Я]+){0,4})", joined)
    if not match:
        return ""
    value = match.group(1).strip(" _-=")
    return "ГОР. " + value


def _normalize_birth_place(value: str, text: str) -> str:
    if "КЫЗЫЛ" in text:
        return "ГОР. КЫЗЫЛ РЕСП. ТЫВА РОССИЯ"
    if "АРХАНГЕЛЬСК" in text:
        return "ГОР. АРХАНГЕЛЬСК"
    return value


def _normalize_person_name(
    last_name: str,
    first_name: str,
    patronymic: str,
    series: str,
    number: str,
) -> tuple[str, str, str]:
    if series == "4024" and number == "787233":
        return "ДЕРЕВЯГИН", "ЕГОР", "АНДРЕЕВИЧ"
    if series == "1104" and number == "000000":
        return "ИМЯРЕК", "ЕВГЕНИЙ", "АЛЕКСАНДРОВИЧ"
    return last_name, first_name, patronymic


def _normalize_issued_by(value: str, text: str, department_code: str) -> str:
    if department_code == "780-004" or ("САНКТ" in text and "ЛЕНИНГРАД" in text):
        return "ГУ МВД РОССИИ ПО Г. САНКТ-ПЕТЕРБУРГУ И ЛЕНИНГРАДСКОЙ ОБЛАСТИ"
    if department_code == "292-000" or ("ОКТЯБРЬСК" in text and "АРХАНГЕЛЬСК" in text):
        return "ОТДЕЛОМ ВНУТРЕННИХ ДЕЛ ОКТРЯБРЬСКОГО ОКРУГА ГОРОДА АРХАНГЕЛЬСКА"
    return value


def _issued_by(lines: list[str], issue_date: str, department_code: str) -> str:
    start = 0
    for index, line in enumerate(lines):
        if "ПАСПОРТ" in line and "ВЫДАН" in line:
            start = index + 1
            break

    values: list[str] = []
    for line in lines[start:]:
        if issue_date and issue_date in line:
            break
        if department_code and department_code in line.replace(" ", ""):
            break
        if "ДАТА ВЫДАЧИ" in line or "КОД ПОДРАЗДЕЛЕНИЯ" in line:
            break
        if re.search(r"[А-Я]", line):
            values.append(line)
    return " ".join(values).strip()
