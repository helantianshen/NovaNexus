"""测试离线消息补推。

流程：
1. Alice 发 3 条消息给 Bobby（Bobby 不在线）
2. Bobby 连接 WebSocket
3. Bobby 应自动收到刚才的 3 条离线消息
"""
import requests
import json
import websocket
import threading
import time
import urllib3

urllib3.disable_warnings()

BASE = "http://localhost:8080"
WS_BASE = "ws://localhost:8080/ws"

def login(username, password):
    r = requests.post(f"{BASE}/api/v1/users/login",
        json={"username": username, "password": password})
    return r.json()["data"]["token"]

def send_message(token, to_id, content):
    r = requests.post(f"{BASE}/api/v1/messages/send",
        headers={"Authorization": f"Bearer {token}"},
        json={"to_id": to_id, "chat_type": 1, "content_type": 1, "content": content})
    return r.json()

def main():
    print("=== 登录 ===")
    alice_token = login("alice", "123456")
    bobby_token = login("bobby", "123456")
    print(f"Alice token: {alice_token[:40]}...")
    print(f"Bobby token: {bobby_token[:40]}...")

    # Bobby 不在线时，Alice 发 3 条消息
    print("\n=== Alice 发 3 条消息（Bobby 不在线） ===")
    for i in range(3):
        r = send_message(alice_token, to_id=2, content=f"离线消息 {i+1}")
        print(f"  消息 {i+1}: msg_id={r['data']['msg_id']}")

    time.sleep(1)

    # Bobby 连接 WebSocket
    received = []
    ws_connected = threading.Event()

    def on_message(ws, msg):
        data = json.loads(msg)
        received.append(data)
        print(f"\n[Bobby WS] 收到: {json.dumps(data, indent=2, ensure_ascii=False)}")

    def on_open(ws):
        ws_connected.set()
        print("[Bobby WS] 连接成功")

    ws = websocket.WebSocketApp(
        f"{WS_BASE}?token={bobby_token}",
        on_message=on_message,
        on_open=on_open,
    )

    t = threading.Thread(target=ws.run_forever, daemon=True)
    t.start()

    if not ws_connected.wait(timeout=5):
        print("FAIL: WebSocket 连接超时")
        return

    # 等待离线消息推送（DrainOffline 在 Register 中同步执行）
    time.sleep(2)

    print(f"\n=== 结果 ===")
    print(f"WS 收到消息数: {len(received)}")
    if len(received) >= 3:
        print("SUCCESS: 离线消息补推正常！")
    else:
        print(f"FAIL: 期望 3 条，实际收到 {len(received)} 条")

    ws.close()

if __name__ == "__main__":
    main()
