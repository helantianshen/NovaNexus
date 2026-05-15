"""
NovaNexus 全接口自动化测试
"""
import requests, json, sys

BASE = "http://localhost:8080"
HEADERS = {"Content-Type": "application/json"}
passed = 0
failed = 0

def test(name, method, path, data=None, auth=None, raw=False, check=None):
    global passed, failed
    url = f"{BASE}{path}"
    h = {**HEADERS}
    if auth:
        h["Authorization"] = f"Bearer {auth}"
    try:
        if method == "GET":    r = requests.get(url, headers=h)
        elif method == "POST":  r = requests.post(url, headers=h, json=data)
        elif method == "PUT":   r = requests.put(url, headers=h, json=data)
        elif method == "DELETE": r = requests.delete(url, headers=h)

        if raw:
            body_str = r.text
            ok = check(body_str) if check else r.status_code == 200
        else:
            body = r.json() if r.text else {}
            gw_code = body.get("code", -1)
            inner = body.get("data", body)
            ok = (check(gw_code, inner) if check else gw_code == 0)

        if ok:
            passed += 1
            print(f"  [PASS] {name}")
        else:
            failed += 1
            detail = json.dumps(body, ensure_ascii=False) if not raw else r.text
            print(f"  [FAIL] {name} — {detail[:150]}")
        return r.json() if (r.text and not raw) else {}
    except Exception as e:
        failed += 1
        print(f"  [FAIL] {name} — {e}")
        return {}

def ok():  return lambda c, d: c == 0 and d.get("base", {}).get("code", 0) == 0
def ng():  return lambda c, d: c != 0
def biz_ng(): return lambda c, d: d.get("base", {}).get("code", 0) != 0

# ============================================================
print("\n" + "=" * 55)
print("1. User Service")
print("=" * 55)

r = test("注册A", "POST", "/api/v1/users/register",
    {"username":"alice","password":"pass123","nickname":"Alice"}, check=ok())
alice_id = r.get("data", {}).get("user_id")

r = test("注册B", "POST", "/api/v1/users/register",
    {"username":"bob123","password":"pass456","nickname":"Bob"}, check=ok())
bob_id = r.get("data", {}).get("user_id")

r = test("注册C", "POST", "/api/v1/users/register",
    {"username":"charlie","password":"pass789","nickname":"Charlie"}, check=ok())
charlie_id = r.get("data", {}).get("user_id")

test("重复注册", "POST", "/api/v1/users/register",
    {"username":"alice","password":"xxxxxx","nickname":"Dup"}, check=biz_ng())

ra = test("登录Alice", "POST", "/api/v1/users/login",
    {"username":"alice","password":"pass123"}, check=ok())
token_a = ra.get("data", {}).get("token")
refresh_a = ra.get("data", {}).get("refresh_token", "")

rb = test("登录Bob", "POST", "/api/v1/users/login",
    {"username":"bob123","password":"pass456"}, check=ok())
token_b = rb.get("data", {}).get("token")

rc = test("登录Charlie", "POST", "/api/v1/users/login",
    {"username":"charlie","password":"pass789"}, check=ok())
token_c = rc.get("data", {}).get("token")

test("错误密码", "POST", "/api/v1/users/login",
    {"username":"alice","password":"wrong!!"}, check=biz_ng())

test("刷新Token", "POST", "/api/v1/users/refresh",
    {"refresh_token": refresh_a}, check=ok())

test("无效刷新Token", "POST", "/api/v1/users/refresh",
    {"refresh_token":"invalid-token-xxx"}, check=biz_ng())

test(f"获取用户{alice_id}", "GET", f"/api/v1/users/{alice_id}", auth=token_a, check=ok())
test("更新昵称", "PUT", "/api/v1/users/profile",
    {"user_id":alice_id,"nickname":"AliceNew"}, auth=token_a, check=ok())

# ============================================================
print("\n" + "=" * 55)
print("2. Friend Service")
print("=" * 55)

test("Alice→Bob 好友申请", "POST", "/api/v1/friends/request",
    {"from_id":alice_id,"to_id":bob_id,"message":"Hi!"}, auth=token_a, check=ok())
test("不能加自己", "POST", "/api/v1/friends/request",
    {"from_id":alice_id,"to_id":alice_id}, auth=token_a, check=biz_ng())
test("重复申请", "POST", "/api/v1/friends/request",
    {"from_id":alice_id,"to_id":bob_id}, auth=token_a, check=biz_ng())

r = test("Bob查看申请", "GET", "/api/v1/friends/requests", auth=token_b, check=ok())
reqs = r.get("data",{}).get("requests",[])
req_id = next((x["request_id"] for x in reqs if x.get("from_id")==alice_id), None)
if req_id:
    test(f"Bob同意申请", "PUT", "/api/v1/friends/request",
        {"user_id":bob_id,"request_id":req_id,"action":2}, auth=token_b, check=ok())

test("Alice好友列表", "GET", "/api/v1/friends", auth=token_a,
    check=lambda c,d: c==0 and len(d.get("friends",[]))>0)
test("Bob好友列表", "GET", "/api/v1/friends", auth=token_b,
    check=lambda c,d: c==0 and len(d.get("friends",[]))>0)

test("Alice给Bob备注", "PUT", f"/api/v1/friends/{bob_id}/remark",
    {"user_id":alice_id,"friend_id":bob_id,"remark":"Bestie"}, auth=token_a, check=ok())

test("Alice拉黑Charlie", "POST", "/api/v1/friends/block",
    {"user_id":alice_id,"blocked_id":charlie_id}, auth=token_a, check=ok())
r = test("Alice黑名单", "GET", "/api/v1/friends/blocks", auth=token_a, check=ok())
test(f"取消拉黑Charlie", "DELETE", f"/api/v1/friends/block/{charlie_id}", auth=token_a, check=ok())

test("Charlie→Alice申请", "POST", "/api/v1/friends/request",
    {"from_id":charlie_id,"to_id":alice_id,"message":"Hey!"}, auth=token_c, check=ok())

# ============================================================
print("\n" + "=" * 55)
print("3. Message Service")
print("=" * 55)

test("Alice发→Bob", "POST", "/api/v1/messages/send",
    {"from_id":alice_id,"to_id":bob_id,"chat_type":1,"content_type":1,"content":"Hello!"}, auth=token_a, check=ok())
test("Bob回→Alice", "POST", "/api/v1/messages/send",
    {"from_id":bob_id,"to_id":alice_id,"chat_type":1,"content_type":1,"content":"Hi!"}, auth=token_b, check=ok())
test("Alice再发→Bob", "POST", "/api/v1/messages/send",
    {"from_id":alice_id,"to_id":bob_id,"chat_type":1,"content_type":1,"content":"How r u?"}, auth=token_a, check=ok())

r = test("聊天记录", "GET",
    f"/api/v1/messages/history?user_id={alice_id}&peer_id={bob_id}&chat_type=1&limit=20",
    auth=token_a, check=lambda c,d: c==0 and len(d.get("messages",[]))>=2)

test("未读计数", "GET",
    f"/api/v1/messages/unread?user_id={bob_id}&peer_id={alice_id}&chat_type=1",
    auth=token_b, check=ok())

msgs = r.get("data",{}).get("messages",[])
mark_ids = [m["msg_id"] for m in msgs if m.get("to_id")==bob_id]
if mark_ids:
    test("标记已读", "POST", "/api/v1/messages/mark_read",
        {"user_id":bob_id,"msg_ids":mark_ids}, auth=token_b, check=ok())

# ============================================================
print("\n" + "=" * 55)
print("4. Group Service")
print("=" * 55)

r = test("Alice创建公开群", "POST", "/api/v1/groups",
    {"owner_id":alice_id,"name":"OpenGroup","type":1}, auth=token_a, check=ok())
gid = r.get("data",{}).get("group_id")

r = test("Alice创建私有群", "POST", "/api/v1/groups",
    {"owner_id":alice_id,"name":"Secret","type":2}, auth=token_a, check=ok())
priv_gid = r.get("data",{}).get("group_id")

if gid:
    test("Bob加入公开群", "POST", f"/api/v1/groups/{gid}/join",
        {"user_id":bob_id,"group_id":gid}, auth=token_b, check=ok())
    test("重复加入", "POST", f"/api/v1/groups/{gid}/join",
        {"user_id":bob_id,"group_id":gid}, auth=token_b, check=biz_ng())
    test("群信息", "GET", f"/api/v1/groups/{gid}", auth=token_a, check=ok())
    test("成员列表", "GET", f"/api/v1/groups/{gid}/members", auth=token_a, check=ok())
    test("设公告", "PUT", f"/api/v1/groups/{gid}/announcement",
        {"user_id":alice_id,"group_id":gid,"announcement":"Welcome!"}, auth=token_a, check=ok())
    test("设Bob为管理员", "PUT", f"/api/v1/groups/{gid}/members/{bob_id}/role",
        {"operator_id":alice_id,"group_id":gid,"member_id":bob_id,"role":2}, auth=token_a, check=ok())

test("我的群", "GET", "/api/v1/groups/mine", auth=token_a,
    check=lambda c,d: c==0 and len(d.get("groups",[]))>=2)

if gid:
    test("Bob退群", "POST", f"/api/v1/groups/{gid}/leave",
        {"user_id":bob_id,"group_id":gid}, auth=token_b, check=ok())
    test("Bob重加公开群", "POST", f"/api/v1/groups/{gid}/join",
        {"user_id":bob_id,"group_id":gid}, auth=token_b, check=ok())
    test("Alice踢出Bob", "DELETE", f"/api/v1/groups/{gid}/members/{bob_id}", auth=token_a, check=ok())

if priv_gid:
    test("Charlie加入私有群被拒", "POST", f"/api/v1/groups/{priv_gid}/join",
        {"user_id":charlie_id,"group_id":priv_gid}, auth=token_c, check=biz_ng())

if gid:
    test("Alice解散群", "DELETE", f"/api/v1/groups/{gid}", auth=token_a, check=ok())

# ============================================================
print("\n" + "=" * 55)
print("5. Ops Endpoints")
print("=" * 55)

test("健康检查 /health", "GET", "/health", raw=True, check=lambda s: s=="ok")
test("指标端点 /metrics", "GET", "/metrics", raw=True, check=lambda s: "http_requests_total" in s or "go_" in s)

# ============================================================
print("\n" + "=" * 55)
print(f"Result: {passed} passed / {passed+failed} total")
if failed:
    print(f"FAIL: {failed} tests failed")
    sys.exit(1)
else:
    print("ALL PASSED")
print("=" * 55)
