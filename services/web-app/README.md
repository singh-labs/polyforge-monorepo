# Web App

React + Vite + TypeScript frontend for the Polyforge control panel.

## Development

```bash
npx nx run web-app:serve
```

The dev server runs on port 3000 and proxies `/api` requests to the control-plane backend on port 8080.

## Build

```bash
npx nx run web-app:build
```

## Test

```bash
npx nx run web-app:test
```

## Docker

```bash
npx nx run web-app:docker
```

Builds a production image using nginx to serve the static assets.
