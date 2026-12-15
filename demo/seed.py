import os
import json
import uuid
from pathlib import Path
from getpass import getpass
from urllib.request import Request, urlopen
from urllib.error import HTTPError

BASE = os.getenv("API_URL", "http://127.0.0.1:8080").rstrip("/")
IMAGES = Path(__file__).resolve().parent / "images"

def request(method, path, data=None, token=None,
            content_type="application/json"):
    headers = {"Content-Type": content_type}

    if token:
        headers["Authorization"] = "Bearer " + token

    if isinstance(data, dict):
        data = json.dumps(data).encode()

    req = Request(
        BASE + path,
        data=data,
        headers=headers,
        method=method
    )

    try:
        with urlopen(req, timeout=30) as response:
            return response.status, json.loads(response.read())
    except HTTPError as error:
        return error.code, json.loads(error.read())

def checked(method, path, expected, **kwargs):
    status, data = request(method, path, **kwargs)

    if status != expected:
        raise RuntimeError(f"{path}: HTTP {status}, {data}")

    return data

# Создание аккаунта или вход
def account(email, username):
    password = getpass(f"Пароль {email}: ")

    credentials = {
        "email": email,
        "password": password
    }

    status, data = request(
        "POST", "/api/v1/auth/login", credentials
    )

    if status == 401:
        checked(
            "POST", "/api/v1/auth/register", 201,
            data={**credentials, "username": username}
        )

        data = checked(
            "POST", "/api/v1/auth/login", 200,
            data=credentials
        )

    elif status != 200:
        raise RuntimeError(f"Ошибка входа: {status}")

    print("[OK] Аккаунт:", email)
    return data["access_token"]

# Загрузка фотографии
def upload(product_id, filename, token):
    boundary = uuid.uuid4().hex

    body = (
        f'--{boundary}\r\n'
        f'Content-Disposition: form-data; name="image"; filename="{filename}"\r\n'
        'Content-Type: image/jpeg\r\n\r\n'
    ).encode()

    body += (IMAGES / filename).read_bytes()
    body += f"\r\n--{boundary}--\r\n".encode()

    checked(
        "POST", f"/api/v1/item/{product_id}/images", 201,
        data=body,
        token=token,
        content_type="multipart/form-data; boundary=" + boundary
    )

# Демонстрационные товары
products = [
    (
        "Летнее платье",
        "Лёгкое хлопковое платье свободного кроя",
        2190, "Женская одежда", "dress"
    ),
    (
        "Классические джинсы",
        "Синие джинсы прямого кроя",
        3290, "Мужская одежда", "jeans"
    ),
    (
        "Белая футболка",
        "Хлопковая футболка",
        990, "Мужская одежда", "tshirt"
    ),
    (
        "Чёрная юбка",
        "Классическая юбка",
        1790, "Женская одежда", "skirt"
    ),
    (
        "Вечернее платье",
        "Длинное платье синего цвета",
        4590, "Женская одежда", "evening"
    )
]

# Проверка файлов
for _, _, _, _, prefix in products:
    for number in (1, 2):
        filename = IMAGES / f"{prefix}_{number}.jpg"

        if not filename.is_file():
            raise RuntimeError(f"Нет файла: {filename}")

token = account("denis@example.com", "DenDem")
account("buyer@example.com", "Покупатель")

me = checked("GET", "/api/v1/auth/me", 200, token=token)
user = me.get("user", me)
owner_id = user.get("id") or user.get("user_id")

if not owner_id:
    raise RuntimeError("Не найден ID владельца")

existing = []
page = 1

while True:
    result = checked(
        "GET", f"/api/v1/item?page={page}&limit=100", 200
    )

    existing.extend(result["items"])

    if not result["pagination"]["has_more"]:
        break

    page += 1

# Заполнение каталога
for title, description, price, category, prefix in products:
    item = next((
        p for p in existing
        if p["title"] == title
        and p["category"] == category
        and p["seller_id"] == owner_id
    ), None)

    if item is None:
        item = checked(
            "POST", "/api/v1/item", 201,
            token=token,
            data={
                "title": title,
                "description": description,
                "price": price,
                "category": category
            }
        )

    images = checked(
        "GET", f'/api/v1/item/{item["id"]}/images', 200
    )

    if len(images) < 2:
        names = {img["original_name"] for img in images}

        for number in (1, 2):
            filename = f"{prefix}_{number}.jpg"

            if filename not in names and len(images) < 2:
                upload(item["id"], filename, token)
                images.append({"original_name": filename})

    print(f'[OK] {title}: фото — {len(images)}')

print("\nДемонстрационные данные подготовлены")
