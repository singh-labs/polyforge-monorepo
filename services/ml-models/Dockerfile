FROM python:3.12-slim
WORKDIR /app

COPY services/ml-models/requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY services/ml-models/server.py ./

EXPOSE 5000
CMD ["python", "server.py"]
