# KRU

Find teammates for hackathons, startups, and side projects.

```
KRU/
  Frontend/     Vite + React app (this is what you open in the browser)
  Backend/      Go API, MySQL, Redis
  meta/         PRD, HLD, design system
```

## Quick start

**Backend** (Go 1.25+, MySQL 8, Redis):

```bash
cd Backend
cp .env.example .env   # set DB_USER, DB_PASSWORD, JWT_SECRET
make migrate
make run               # http://localhost:8080
```

**Frontend:**

```bash
cd Frontend
npm install
npm run dev            # http://localhost:5173
```

Sign up, complete your builder profile (bio + a skill + a role), then use Discover to build / skip / superbuild.

See [Backend/README.md](Backend/README.md) and [Frontend/README.md](Frontend/README.md) for APIs, OAuth, and quotas.
