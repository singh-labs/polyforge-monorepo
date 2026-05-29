import pytest

@pytest.mark.regression
def test_task_crud_lifecycle(api_client):
    # 1. Create
    payload = {
        "title": "E2E Test Task",
        "description": "Created by pytest",
        "priority": "critical"
    }
    create_res = api_client.post("/api/v1/tasks", json=payload)
    assert create_res.status_code == 201
    task_id = create_res.json()["id"]
    assert create_res.json()["status"] == "pending"

    # 2. Read
    get_res = api_client.get(f"/api/v1/tasks/{task_id}")
    assert get_res.status_code == 200
    assert get_res.json()["title"] == "E2E Test Task"

    # 3. Update
    update_res = api_client.put(f"/api/v1/tasks/{task_id}", json={"status": "in_progress"})
    assert update_res.status_code == 200
    assert update_res.json()["status"] == "in_progress"

    # 4. List (ensure it's in the list)
    list_res = api_client.get("/api/v1/tasks")
    assert list_res.status_code == 200
    tasks = list_res.json()
    assert any(t["id"] == task_id for t in tasks)

    # 5. Delete
    del_res = api_client.delete(f"/api/v1/tasks/{task_id}")
    assert del_res.status_code == 204

    # 6. Verify Delete
    get_after_del = api_client.get(f"/api/v1/tasks/{task_id}")
    assert get_after_del.status_code == 404
