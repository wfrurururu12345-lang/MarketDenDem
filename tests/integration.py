import os
import json
import uuid
import zlib
import struct
from getpass import getpass
from urllib.request import Request, urlopen
from urllib.error import HTTPError
from urllib.parse import urlencode

BASE = os.getenv("API_URL", "http://127.0.0.1:8080").rstrip("/")

def request(method, path, status, data=None, token=None, content_type="application/json"):
    headers = {"Content-Type": content_type}

    if token:
        headers["Authorization"] = "Bearer " + token

    if isinstance(data, dict):
        data = json.dumps(data).encode()

    req = Request(BASE + path, data=data, headers=headers, method=method)

    try:
        with urlopen(req, timeout=30) as response:
            code, body = response.status, response.read()
    except HTTPError as error:
        code, body = error.code, error.read()

    if code != status:
        raise RuntimeError(f"{method} {path}: ожидалось {status}, получено {code}")

    return body

def login(email):
    password = getpass(f"Пароль {email}: ")

    body = request("POST", "/api/v1/auth/login", 200, {
        "email": email,
        "password": password
    })

    return json.loads(body)["access_token"]

# Проверка сервисов
request("GET", "/health", 200)
request("GET", "/health/storage", 200)
print("[OK] PostgreSQL и MinIO")

# Авторизация
token = login("denis@example.com")
buyer = login("buyer@example.com")

request("GET", "/api/v1/auth/me", 200, token=token)
request("GET", "/api/v1/auth/me", 401)
print("[OK] Авторизация")

# Временный товар
category = "Тест-" + uuid.uuid4().hex

product = {
    "title": "Тестовое платье",
    "description": "Интеграционный тест",
    "price": 1200,
    "category": category
}

item = json.loads(request(
    "POST", "/api/v1/item", 201, product, token
))

path = "/api/v1/item/" + item["id"]

try:
    request("GET", path, 200)

    product["price"] = 1100
    updated = json.loads(request("PUT", path, 200, product, token))

    assert updated["price"] == 1100
    print("[OK] Создание и изменение товара")

    request("PUT", path, 403, product, buyer)
    request("DELETE", path, 403, token=buyer)
    print("[OK] Проверка владельца")

    # Поиск с опечаткой
    query = urlencode({
        "q": "патье",
        "category": category,
        "max_price": "1500"
    })

    result = json.loads(request(
        "GET", "/api/v1/search?" + query, 200
    ))

    assert any(p["id"] == item["id"] for p in result["items"])
    print("[OK] Поиск и фильтрация")

    # Тестовое PNG
    def chunk(name, data):
        return (
            struct.pack(">I", len(data)) + name + data +
            struct.pack(">I", zlib.crc32(name + data) & 0xffffffff)
        )

    png = (
        b"\x89PNG\r\n\x1a\n" +
        chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 2, 0, 0, 0)) +
        chunk(b"IDAT", zlib.compress(b"\x00\xff\x00\x00")) +
        chunk(b"IEND", b"")
    )

    boundary = uuid.uuid4().hex

    body = (
        f'--{boundary}\r\n'
        'Content-Disposition: form-data; name="image"; filename="test.png"\r\n'
        'Content-Type: image/png\r\n\r\n'
    ).encode() + png + f"\r\n--{boundary}--\r\n".encode()

    content_type = "multipart/form-data; boundary=" + boundary

    request("POST", path + "/images", 403, body, buyer, content_type)

    img = json.loads(request(
        "POST", path + "/images", 201, body, token, content_type
    ))

    received = request("GET", img["url"], 200)
    assert received == png

    request("DELETE", img["url"], 403, token=buyer)
    print("[OK] Загрузка, получение и защита изображения")

    request("DELETE", img["url"], 204, token=token)
    request("GET", img["url"], 404)
    print("[OK] Удаление изображения")

finally:
    request("DELETE", path, 204, token=token)

request("GET", path, 404)
print("[OK] Удаление товара")

print("\nВсе интеграционные тесты пройдены")
