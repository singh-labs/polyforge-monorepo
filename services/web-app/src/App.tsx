import React, { useState, useEffect } from "react";
import { Plus, Clock, Activity, CheckCircle, XCircle } from "lucide-react";
import { formatDistanceToNow } from "date-fns";

// @ts-expect-error -- CSS side-effect import is handled by the bundler.
import "./index.css";

interface Task {
  id: string;
  title: string;
  description: string;
  status: "pending" | "in_progress" | "completed" | "failed";
  priority: "low" | "medium" | "high" | "critical";
  assignee: string;
  created_at: string;
  scheduled_at?: string;
}

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [stats, setStats] = useState<any>({});
  const [isModalOpen, setModalOpen] = useState(false);
  const [newTask, setNewTask] = useState({ title: "", description: "", priority: "low", scheduled_at: "" });

  const fetchData = async () => {
    try {
      const [tasksRes, statsRes] = await Promise.all([fetch("/api/v1/tasks"), fetch("/api/v1/stats")]);
      setTasks((await tasksRes.json()) || []);
      setStats((await statsRes.json()) || {});
    } catch (err) {
      console.error("Failed to fetch", err);
    }
  };

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 3000); // Auto-refresh for scheduler demo
    return () => clearInterval(interval);
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    const payload: any = { ...newTask };
    if (payload.scheduled_at) {
      payload.scheduled_at = new Date(payload.scheduled_at).toISOString();
    } else {
      delete payload.scheduled_at;
    }

    await fetch("/api/v1/tasks", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    setModalOpen(false);
    setNewTask({ title: "", description: "", priority: "low", scheduled_at: "" });
    fetchData();
  };

  const columns = [
    {
      id: "pending",
      label: "Pending",
      icon: (
        <Clock
          size={16}
          color="var(--status-pending)"
        />
      ),
    },
    {
      id: "in_progress",
      label: "In Progress",
      icon: (
        <Activity
          size={16}
          color="var(--status-progress)"
        />
      ),
    },
    {
      id: "completed",
      label: "Completed",
      icon: (
        <CheckCircle
          size={16}
          color="var(--status-done)"
        />
      ),
    },
    {
      id: "failed",
      label: "Failed",
      icon: (
        <XCircle
          size={16}
          color="var(--status-fail)"
        />
      ),
    },
  ];

  return (
    <div className="app-container">
      <header>
        <div>
          <h1 style={{ margin: "0 0 0.5rem 0" }}>Polyforge</h1>
          <p style={{ margin: 0, color: "var(--text-muted)" }}>Task Management & Orchestration POC</p>
        </div>

        <div className="glass-panel stats-bar">
          <div className="stat-item">
            <span className="stat-label">Total Tasks</span>
            <span className="stat-value">{stats.total || 0}</span>
          </div>
          <div className="stat-item">
            <span className="stat-label">Pending</span>
            <span
              className="stat-value"
              style={{ color: "var(--status-pending)" }}
            >
              {stats.pending || 0}
            </span>
          </div>
          <div className="stat-item">
            <span className="stat-label">Active</span>
            <span
              className="stat-value"
              style={{ color: "var(--status-progress)" }}
            >
              {stats.in_progress || 0}
            </span>
          </div>
        </div>

        <button
          className="create-btn"
          onClick={() => setModalOpen(true)}
        >
          <Plus size={18} /> New Task
        </button>
      </header>

      <main className="board">
        {columns.map((col) => (
          <div
            key={col.id}
            className="glass-panel column"
          >
            <div className="column-header">
              <div style={{ display: "flex", alignItems: "center", gap: "0.5rem" }}>
                {col.icon} {col.label}
              </div>
              <span
                className="badge"
                style={{ background: "rgba(255,255,255,0.1)" }}
              >
                {tasks.filter((t) => t.status === col.id).length}
              </span>
            </div>

            {tasks
              .filter((t) => t.status === col.id)
              .map((task) => (
                <div
                  key={task.id}
                  className="task-card"
                >
                  <h4 className="task-title">{task.title}</h4>
                  <p className="task-desc">{task.description}</p>
                  <div className="task-meta">
                    <span className={`badge ${task.priority}`}>{task.priority}</span>
                    <span>{formatDistanceToNow(new Date(task.created_at))} ago</span>
                  </div>
                  {task.scheduled_at && (
                    <div
                      style={{
                        marginTop: "0.5rem",
                        fontSize: "0.75rem",
                        color: "var(--accent-blue)",
                        display: "flex",
                        alignItems: "center",
                        gap: "0.25rem",
                      }}
                    >
                      <Clock size={12} /> Scheduled: {new Date(task.scheduled_at).toLocaleTimeString()}
                    </div>
                  )}
                </div>
              ))}
          </div>
        ))}
      </main>

      {isModalOpen && (
        <div className="modal-overlay">
          <div className="glass-panel modal-content">
            <h2 style={{ marginTop: 0 }}>Create Task</h2>
            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label>Title</label>
                <input
                  required
                  className="form-control"
                  value={newTask.title}
                  onChange={(e) => setNewTask({ ...newTask, title: e.target.value })}
                  placeholder="e.g. Deploy monitoring stack"
                />
              </div>
              <div className="form-group">
                <label>Description</label>
                <textarea
                  className="form-control"
                  rows={3}
                  value={newTask.description}
                  onChange={(e) => setNewTask({ ...newTask, description: e.target.value })}
                />
              </div>
              <div className="form-group">
                <label>Priority</label>
                <select
                  className="form-control"
                  value={newTask.priority}
                  onChange={(e) => setNewTask({ ...newTask, priority: e.target.value })}
                >
                  <option value="low">Low</option>
                  <option value="medium">Medium</option>
                  <option value="high">High</option>
                  <option value="critical">Critical</option>
                </select>
              </div>
              <div className="form-group">
                <label>Schedule Execution (Optional)</label>
                <input
                  type="datetime-local"
                  className="form-control"
                  value={newTask.scheduled_at}
                  onChange={(e) => setNewTask({ ...newTask, scheduled_at: e.target.value })}
                />
                <small style={{ color: "var(--text-muted)" }}>Leave empty for immediate / manual processing</small>
              </div>

              <div className="modal-actions">
                <button
                  type="button"
                  className="btn-cancel"
                  onClick={() => setModalOpen(false)}
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="create-btn"
                >
                  Create Task
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
