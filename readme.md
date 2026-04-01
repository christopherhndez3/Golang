# Game Vault API

API REST desarrollada en Go con net/http nativo.

## Requisitos
- Go 1.22+
- PostgreSQL 15+


## Endpoints
- GET  /api/search?q={nombre}
- GET  /api/games/{rawg_id}
- GET  /api/library
- POST /api/library
- PUT  /api/library/{id}
- DELETE /api/library/{id}
- GET  /api/library/stats