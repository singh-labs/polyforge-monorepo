import pytest
from server import app, predict_priority

@pytest.fixture
def client():
    app.config["TESTING"] = True
    with app.test_client() as client:
        yield client

def test_health(client):
    res = client.get("/health")
    assert res.status_code == 200
    assert res.json == {"status": "healthy"}

def test_predict_priority_critical():
    assert predict_priority("Urgent Outage", "System is down") == "critical"

def test_predict_priority_high():
    assert predict_priority("Deploy new version", "To prod") == "high"

def test_predict_priority_low():
    assert predict_priority("Regular task", "Nothing special") == "low"

def test_predict_endpoint(client):
    res = client.post("/predict", json={"title": "Fix critical bug", "description": ""})
    assert res.status_code == 200
    assert res.json["priority"] == "critical"
