# agentsrouter

One API for agent tools, with one key and one prepaid balance. Tool results can be screened for prompt injection.

Needs Go 1.27, Node 22.18 or newer, Docker and the Laravel CLI.

```sh
cp .env.example .env     # then: laravel key:generate
npm install
make up                  # Postgres in Docker
make migrate
laravel dev              # dashboard: http://localhost:8000
make relay               # API for agents: http://localhost:8080
```

How the code is organised, and the rules for changing it: [AGENTS.md](AGENTS.md).
