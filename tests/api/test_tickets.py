import json
import re

import pytest
import requests

BASE = "http://127.0.0.1:8080"
INPUT = dict(company="QA", subject="Invoice", message="Please send receipt")


def call(method, path="/tickets", status=200, **kwargs):
    response = requests.request(method, BASE + path, timeout=8, **kwargs)
    assert response.status_code == status, response.text[:300]
    assert response.headers["Content-Type"].startswith("application/json")
    body = response.json()
    if status >= 400:
        assert body["error"]
    return body


@pytest.fixture
def ticket():
    return call("POST", status=201, json=INPUT)


def test_health():
    assert call("GET", "/healthz") == {"status": "ok"}


def test_defaults(ticket):
    assert re.fullmatch(r"TKT-[A-F0-9]{16}", ticket["id"])
    assert (ticket["channel"], ticket["status"]) == ("Email", "open")
    assert ticket["created_at"] == ticket["updated_at"]


@pytest.mark.parametrize("field", ["company", "subject", "message"])
@pytest.mark.parametrize("value", [None, "   ", ""])
def test_required(field, value):
    data = INPUT.copy()
    if value is None:
        del data[field]
    else:
        data[field] = value
    assert "required" in call("POST", status=400, json=data)["error"]


@pytest.mark.parametrize("field,limit", [("subject", 240), ("message", 12000)])
@pytest.mark.parametrize("extra", [0, 1])
def test_length(field, limit, extra):
    value = "x" * (limit + extra)
    result = call("POST", status=400 if extra else 201, json={**INPUT, field: value})
    if not extra:
        assert result[field] == value


@pytest.mark.parametrize("suffix", ["{}", "garbage", " null"])
def test_trailing_json(suffix):
    call("POST", status=400, data=json.dumps(INPUT) + suffix)


@pytest.mark.parametrize("body", ["{", "[]", '{"unknown":1}', '{"company":2}'])
def test_invalid_json(body):
    assert "JSON" in call("POST", status=400, data=body)["error"]


@pytest.mark.parametrize("message,category,priority", [
    ("Production 503", "Bug", "Urgent"),
    ("duplicate charge", "Billing", "High"),
    ("SSO setup", "Technical", "High"),
    ("please add dark mode", "Feature request", "Low"),
    ("how to invite", "How-to", "Low"),
    ("speak with sales", "Other", "Low"),
])
def test_triage(message, category, priority):
    item = call("POST", status=201, json=dict(company=" QA ", subject="Help", message=message))
    assert (item["company"], item["category"], item["priority"]) == ("QA", category, priority)
    assert item["analysis_source"] == "heuristic"
    assert item["draft"] and item["reason"] and 0 <= item["confidence"] <= 100


@pytest.mark.parametrize("key", ["status", "category", "priority"])
def test_filters(ticket, key):
    result = call("GET", params={key: ticket[key]})
    rows = result["tickets"]
    assert len(rows) == result["count"]
    assert ticket["id"] in {row["id"] for row in rows}
    assert all(row[key] == ticket[key] for row in rows)
    call("GET", status=400, params={key: "unknown"})


@pytest.mark.parametrize("change", [{}, {"category": "bad"}, {"priority": "bad"},
                                    {"sentiment": "bad"}, {"status": "bad"}, {"id": "new"}])
def test_invalid_patch(ticket, change):
    call("PATCH", "/tickets/" + ticket["id"], status=400, json=change)
    assert ticket in call("GET")["tickets"]


@pytest.mark.parametrize("key,value", [
    ("category", "Other"), ("priority", "Urgent"), ("sentiment", "Positive"),
    ("status", "in_progress"), ("status", "resolved"), ("status", "closed"), ("draft", "已处理"),
])
def test_update(ticket, key, value):
    updated = call("PATCH", "/tickets/" + ticket["id"], json={key: value})
    assert updated[key] == value and updated["id"] == ticket["id"]
    assert updated in call("GET")["tickets"]


def test_missing():
    call("PATCH", "/tickets/absent", status=404, json={"status": "closed"})
