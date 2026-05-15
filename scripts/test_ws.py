"""Test WebSocket real-time push for NovaNexus.

Usage:
    python scripts/test_ws.py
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
    data = r.json()["data"]
    return data["token"], data["refresh_token"]

def send_message(token, to_id, content):
    r = requests.post(f"{BASE}/api/v1/messages/send",
        headers={"Authorization": f"Bearer {token}"},
        json={"to_id": to_id, "chat_type": 1, "content_type": 1, "content": content})
    return r.json()

def get_history(token, peer_id):
    r = requests.get(f"{BASE}/api/v1/messages/history",
        headers={"Authorization": f"Bearer {token}"},
        params={"peer_id": peer_id, "chat_type": 1, "limit": 20})
    return r.json()

def main():
    print("=== Login Alice & Bobby ===")
    alice_token, _ = login("alice", "123456")
    bobby_token, _ = login("bobby", "123456")
    print(f"Alice token: {alice_token[:40]}...")
    print(f"Bobby token: {bobby_token[:40]}...")

    # Connect Bobby via WebSocket
    received = []
    ws_connected = threading.Event()

    def on_message(ws, msg):
        data = json.loads(msg)
        received.append(data)
        print(f"\n[BOBBY WS] Received: {json.dumps(data, indent=2)}")

    def on_open(ws):
        ws_connected.set()
        print("[BOBBY WS] Connected")

    def on_error(ws, err):
        print(f"[BOBBY WS] Error: {err}")

    ws = websocket.WebSocketApp(
        f"{WS_BASE}?token={bobby_token}",
        on_message=on_message,
        on_open=on_open,
        on_error=on_error,
    )

    t = threading.Thread(target=ws.run_forever, daemon=True)
    t.start()

    if not ws_connected.wait(timeout=5):
        print("FAIL: WebSocket connection timeout")
        return

    time.sleep(1)

    # Alice sends message to Bobby while Bobby is connected via WS
    print("\n=== Alice sends message to Bobby ===")
    r = send_message(alice_token, to_id=2, content="Hey Bobby, this is real-time!")
    print(f"Send result: {json.dumps(r, indent=2)}")

    # Wait for WS delivery
    time.sleep(2)

    # Check history
    print("\n=== History ===")
    history = get_history(alice_token, peer_id=2)
    count = len(history.get("data", {}).get("messages", []))
    ws_count = len(received)
    print(f"History messages: {count}")
    print(f"WS received messages: {ws_count}")

    if ws_count > 0:
        print("\n=== SUCCESS: Real-time push works! ===")
    else:
        print("\n=== FAIL: No WS message received ===")

    ws.close()


if __name__ == "__main__":
    main()
