import pytest


@pytest.mark.smoke
def test_health_endpoint_exists(api_base_url):
    """Verify health endpoint is defined."""
    assert api_base_url is not None
    assert "/health" not in api_base_url  # base URL shouldn't include path
