# AEVO frontend

Next.js App Router project. From this directory run `npm ci` and `npm run dev`, then open http://localhost:3000. Use `npm run build` and `npm start` for production.

- `/` — original electric mobility hero.
- `/login` — authenticates against the Go backend and redirects to `/dashboard` on success. Both `/dashboard` and `/vote` check the session against Go before rendering. Missing or expired sessions redirect to `/login`; the ballot data is still a preview.

## Local login

1. Start the Go backend and run `go run ./cmd/seed-user` from `backend/` (see [the backend instructions](../backend/doc.md#seed-a-user)). The default credentials are `member@example.com` / `password123`.
2. Add the backend origin to `frontend/.env` (or `.env.local`) and restart the frontend if it's running:

   ```dotenv
   BACKEND_URL=http://127.0.0.1:8080
   ```

3. Open http://localhost:3000/login and log in with `member@example.com` / `password123`.

The browser posts to the same-origin Next.js `/api/login` route. That route reads `BACKEND_URL` on the server, forwards the request to Go, and relays Go's secure, HTTP-only session cookie to the browser. Serve the frontend over HTTPS outside of localhost so the browser accepts the cookie.

The previous static frontend is archived in `../static-frontend/`.
