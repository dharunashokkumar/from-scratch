"""Local test harness for /lab/orders/handler.py (Lambda cannot run in the fake AWS)."""
import importlib
import json
import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.environ.get("HANDLER_DIR", "/lab/orders"))


class FakeContext:
    function_name = "shop-orders"
    memory_limit_in_mb = 256
    aws_request_id = "test-req-1"

    def get_remaining_time_in_millis(self):
        return 10000


def call(mod, body):
    event = {"httpMethod": "POST", "path": "/orders", "body": body if body is None else json.dumps(body)}
    out = mod.lambda_handler(event, FakeContext())
    assert isinstance(out, dict), f"handler must return a dict, got {type(out).__name__}"
    assert "statusCode" in out and "body" in out, "return {'statusCode': ..., 'body': ...}"
    return out["statusCode"], json.loads(out["body"])


ok = True


def case(name, got, want):
    global ok
    good = got == want
    ok = ok and good
    print(("PASS " if good else "FAIL ") + name + ("" if good else f": got {got!r}, want {want!r}"))


os.environ["TAX_RATE"] = "0.18"
try:
    mod = importlib.import_module("handler")
    order = {"order_id": "o-1001", "items": [
        {"sku": "tea-500g", "price": 180, "qty": 2},
        {"sku": "rice-5kg", "price": 420, "qty": 1}]}
    s, b = call(mod, order)
    case("ravi's order -> 200", s, 200)
    case("ravi's order -> totals", b, {"order_id": "o-1001", "subtotal": 780, "tax": 140.4, "total": 920.4})
    s, b = call(mod, {"order_id": "o-1002", "items": []})
    case("empty items -> 400", (s, b.get("error")), (400, "no items"))
    s, b = call(mod, None)
    case("no body -> 400", s, 400)
    os.environ["TAX_RATE"] = "0.05"
    mod = importlib.reload(mod)
    s, b = call(mod, {"order_id": "o-1003", "items": [{"sku": "pen", "price": 10.5, "qty": 4}]})
    case("TAX_RATE=0.05 from env", b, {"order_id": "o-1003", "subtotal": 42.0, "tax": 2.1, "total": 44.1})
except Exception as exc:  # noqa: BLE001
    ok = False
    print(f"FAIL handler crashed: {type(exc).__name__}: {exc}")

print("ALL TESTS PASS" if ok else "SOME TESTS FAIL")
sys.exit(0 if ok else 1)
