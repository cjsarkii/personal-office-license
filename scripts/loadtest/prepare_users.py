import concurrent.futures
import json
import os
import urllib.error
import urllib.request

BASE_URL = "http://127.0.0.1:8080"
USER_COUNT = 200
PASSWORD = "LoadTest1234!"
OUTPUT_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "users_200.json")


def post_json(path, payload):
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        f"{BASE_URL}{path}",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return resp.status, dict(resp.headers), resp.read().decode("utf-8")
    except urllib.error.HTTPError as e:
        return e.code, dict(e.headers), e.read().decode("utf-8")


def prepare_one(index):
    username = f"loadtest_{index:03d}"
    phone = f"010-9900-{index:04d}"

    signup_status, _, signup_body = post_json(
        "/api/auth/signup",
        {
            "username": username,
            "password": PASSWORD,
            "name": "테스터",
            "birth_date": "1995-01-01",
            "phone": phone,
        },
    )
    if signup_status not in (201, 409):
        raise RuntimeError(f"{username} 회원가입 실패 ({signup_status}): {signup_body}")

    login_status, headers, login_body = post_json(
        "/api/auth/login",
        {"username": username, "password": PASSWORD},
    )
    if login_status != 200:
        raise RuntimeError(f"{username} 로그인 실패 ({login_status}): {login_body}")

    raw_cookie = headers.get("Set-Cookie") or headers.get("set-cookie")
    if not raw_cookie:
        raise RuntimeError(f"{username} 세션 쿠키 누락")

    cookie_header = raw_cookie.split(";")[0]
    return {"username": username, "cookie": cookie_header}


def main():
    results = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as executor:
        futures = [executor.submit(prepare_one, i) for i in range(1, USER_COUNT + 1)]
        for fut in concurrent.futures.as_completed(futures):
            results.append(fut.result())

    results.sort(key=lambda item: item["username"])
    with open(OUTPUT_PATH, "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=2)

    print(f"테스트 계정 {len(results)}개 준비 완료 -> {OUTPUT_PATH}")


if __name__ == "__main__":
    main()
