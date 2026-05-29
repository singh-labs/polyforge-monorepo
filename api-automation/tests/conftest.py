import os
import pytest


@pytest.fixture
def api_base_url():
    """Base URL for the control plane API."""
    return os.getenv("API_BASE_URL", "http://localhost:8080")
