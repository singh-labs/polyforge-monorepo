from flask import Flask, request, jsonify

app = Flask(__name__)

def predict_priority(title, description):
    text = (title + " " + description).lower()
    
    critical_keywords = ["outage", "urgent", "critical", "security", "breach"]
    high_keywords = ["deploy", "prod", "production", "crash"]
    medium_keywords = ["update", "refactor", "cleanup", "fix"]
    
    if any(k in text for k in critical_keywords):
        return "critical"
    if any(k in text for k in high_keywords):
        return "high"
    if any(k in text for k in medium_keywords):
        return "medium"
        
    return "low"

@app.route("/health", methods=["GET"])
def health():
    return jsonify({"status": "healthy"}), 200

@app.route("/predict", methods=["POST"])
def predict():
    data = request.json
    if not data or "title" not in data or "description" not in data:
        return jsonify({"error": "invalid payload"}), 400
        
    priority = predict_priority(data["title"], data["description"])
    
    return jsonify({"priority": priority}), 200

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
