import pytest

@pytest.mark.smoke
def test_health_endpoint_exists(api_client):
    res = api_client.get("/health")
    assert res.status_code == 200
    assert res.json() == {"status": "healthy"}

@pytest.mark.smoke
def test_ready_endpoint_exists(api_client):
    res = api_client.get("/ready")
    assert res.status_code == 200
    assert res.json() == {"status": "ready"}
