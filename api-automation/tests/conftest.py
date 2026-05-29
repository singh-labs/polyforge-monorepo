import os
import pytest
import requests
import uuid

@pytest.fixture
def api_base_url():
    """Base URL for the control plane API."""
    return os.getenv("API_BASE_URL", "http://localhost:8080")

@pytest.fixture
def api_client(api_base_url):
    class Client:
        def get(self, path, **kwargs):
            return requests.get(f"{api_base_url}{path}", **kwargs)
        def post(self, path, **kwargs):
            return requests.post(f"{api_base_url}{path}", **kwargs)
        def put(self, path, **kwargs):
            return requests.put(f"{api_base_url}{path}", **kwargs)
        def delete(self, path, **kwargs):
            return requests.delete(f"{api_base_url}{path}", **kwargs)
    return Client()
