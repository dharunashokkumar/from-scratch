import json
import os


def lambda_handler(event, context):
    """API Gateway (proxy) event in, order total out. Stateless: no globals change."""
    tax_rate = float(os.environ.get("TAX_RATE", "0.18"))
    try:
        order = json.loads(event.get("body") or "{}")
    except json.JSONDecodeError:
        return {"statusCode": 400, "body": json.dumps({"error": "body is not JSON"})}
    items = order.get("items") or []
    if not items:
        return {"statusCode": 400, "body": json.dumps({"error": "no items"})}
    subtotal = round(sum(i["price"] * i["qty"] for i in items), 2)
    tax = round(subtotal * tax_rate, 2)
    result = {
        "order_id": order.get("order_id"),
        "subtotal": subtotal,
        "tax": tax,
        "total": round(subtotal + tax, 2),
    }
    return {"statusCode": 200, "body": json.dumps(result)}
