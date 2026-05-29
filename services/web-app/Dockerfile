# Web App — React/Vite
FROM node:20-alpine AS builder
WORKDIR /app
COPY services/web-app/package.json services/web-app/package-lock.json* ./
RUN npm ci
COPY services/web-app/ .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY services/web-app/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
