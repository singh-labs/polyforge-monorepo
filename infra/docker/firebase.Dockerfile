FROM eclipse-temurin:21-jre-jammy

# Install Node.js 20 and Firebase tools
RUN apt-get update && apt-get install -y curl bash && \
    curl -fsSL https://deb.nodesource.com/setup_20.x | bash - && \
    apt-get install -y nodejs && \
    npm install -g firebase-tools && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

WORKDIR /app

EXPOSE 4000 8082

CMD ["firebase", "emulators:start", "--project", "polyforge-dev"]
