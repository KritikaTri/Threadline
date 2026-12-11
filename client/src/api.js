// Central place to resolve the backend's HTTP and WebSocket URLs.
//
// In development (`npm start`), the React dev server runs on its own port
// (4000) separate from the Go backend (3000 for HTTP, 3001 for WebSocket),
// so we talk to those ports directly.
//
// In production, Caddy is the only service exposed to the outside world
// (see docker-compose.yml: go-app/frontend are bound to 127.0.0.1 only) and
// it reverse-proxies both /api/* and /ws to the backend on the same :80
// origin the page was served from. That means the frontend never needs to
// know a hostname/domain/IP ahead of time - relative, same-origin URLs just
// work no matter where (or under what name) the app is deployed.
const isDevelopment = process.env.NODE_ENV === 'development';

export const API_BASE_URL = isDevelopment ? 'http://localhost:3000/api' : '/api';

export const WS_URL = isDevelopment
  ? 'ws://localhost:3001/ws'
  : `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/ws`;
