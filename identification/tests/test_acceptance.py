from __future__ import annotations

from pathlib import Path


def _upload(path: Path):
    return ("image.png", path.read_bytes(), "image/png")


def test_enroll_and_identify_same_user(client, sample_images):
    img_a, _ = sample_images
    enroll = client.post(
        "/v1/enroll",
        data={"person_id": "user-1"},
        files={"image": _upload(img_a)},
    )
    assert enroll.status_code == 200
    payload = enroll.json()
    assert payload["person_id"] == "user-1"
    assert isinstance(payload["template_id"], int)

    identify = client.post("/v1/identify", data={"top_k": 5}, files={"image": _upload(img_a)})
    assert identify.status_code == 200
    response = identify.json()
    assert response["decision"] == "match"
    assert response["best_match"]["person_id"] == "user-1"


def test_identify_unknown_other_image(client, sample_images):
    img_a, img_b = sample_images
    enroll = client.post(
        "/v1/enroll",
        data={"person_id": "user-1"},
        files={"image": _upload(img_a)},
    )
    assert enroll.status_code == 200

    identify = client.post("/v1/identify", data={"top_k": 5}, files={"image": _upload(img_b)})
    assert identify.status_code == 200
    response = identify.json()
    assert response["decision"] == "unknown"
    assert response["best_match"] is None


def test_passport_face_verify_match(client, sample_images):
    img_a, _ = sample_images
    response = client.post(
        "/v1/passport/verify-face",
        files={
            "passport_image": _upload(img_a),
            "face_image": _upload(img_a),
        },
    )

    assert response.status_code == 200
    payload = response.json()
    assert payload["decision"] == "match"
    assert payload["score"] >= payload["threshold"]


def test_passport_face_verify_mismatch(client, sample_images):
    img_a, img_b = sample_images
    response = client.post(
        "/v1/passport/verify-face",
        files={
            "passport_image": _upload(img_a),
            "face_image": _upload(img_b),
        },
    )

    assert response.status_code == 200
    payload = response.json()
    assert payload["decision"] == "mismatch"
    assert payload["score"] < payload["threshold"]


def test_passport_face_verify_review(client, sample_images):
    img_a, _ = sample_images
    response = client.post(
        "/v1/passport/verify-face",
        files={
            "passport_image": _upload(img_a),
            "face_image": ("image.png", b"review-2", "image/png"),
        },
    )

    assert response.status_code == 200
    payload = response.json()
    assert payload["decision"] == "review"
    assert payload["score"] < payload["threshold"]
