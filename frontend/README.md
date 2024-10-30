# Ranked Choice Voting Simulator Frontend

Created with ViteJS

## Requirements

1. `node@18.17.1`
2. `pnpm@8.15.1`

## Getting Started

To start the development server

1. `pnpm install`
2. `pnpm dev`

## Working with the Backend

To disable backend mocking with [Mock Service Worker](https://mswjs.io/), set the following in `.env`

```
VITE_MOCK_API=false
```

To point the frontend to a different backend, set the following in `.env`

```
VITE_API_URL=http://localhost:3000
```

## Mocks

Expected endpoints for the backend are mocked out in `src/mocks/handlers.ts`
