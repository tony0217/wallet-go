# Wallet

Billetera con cuentas, saldos y transferencias en MXN. API en Go y PostgreSQL.

Estado actual: base del proyecto, con cuentas y movimientos en la base, datos de prueba y `GET /healthz`.

## Requisitos

Docker con Docker Compose. No hace falta instalar Go ni PostgreSQL.

## Levantar

Crea el archivo de variables locales una sola vez:

```powershell
Copy-Item .env.example .env
```

Levanta la base, aplica las migraciones e inicia la API:

```powershell
docker compose up --build
```

La API queda en <http://localhost:8080/healthz>. Responde 200 si la base está disponible y 503 si no.

Para ver los datos con un cliente como DBeaver: host `localhost`, puerto `5432`, base `wallet` y usuario `wallet`. La contraseña es `POSTGRES_PASSWORD`, en `.env`. El puerto solo acepta conexiones desde el propio equipo.

## Datos de prueba

```powershell
docker compose run --rm --build seed
```

Crea tres cuentas de demostración, cada una con su saldo inicial registrado como movimiento `initial_deposit`. Se puede repetir: solo crea las que falten y no cambia las existentes.

## Probar

Las pruebas usan otra base, `db-test`, que vive en memoria y nunca toca los datos de desarrollo.

```powershell
docker compose run --rm tools go test -race ./...
```

Para empezar con una base de pruebas vacía:

```powershell
docker compose rm --stop --force db-test
```

Para probar la API a mano, importa `postman/wallet.postman_collection.json` en Postman. La variable `baseUrl` apunta a `http://localhost:8080`.

## Analizar

```powershell
docker compose run --rm tools go vet ./...
```

```powershell
docker compose run --rm tools golangci-lint run
```

```powershell
docker compose run --rm tools gosec ./...
```

```powershell
docker compose run --rm tools govulncheck ./...
```

## Detener

```powershell
docker compose --profile tools down
```

Los datos de desarrollo se conservan en un volumen. Para borrarlos también, agrega `--volumes`.

## Estructura

```
backend/
  cmd/api/             arranque del servicio
  cmd/seed/            carga de datos de prueba
  internal/config/     variables de entorno
  internal/httpapi/    rutas y respuestas HTTP
  internal/postgres/   conexión a PostgreSQL
  internal/seed/       cuentas de demostración
  migrations/          esquema en SQL versionado
```

## Decisiones técnicas

- **Dinero en centavos (`BIGINT`).** Los decimales de punto flotante pierden precisión.
- **La base también protege el saldo.** Un `CHECK` impide saldos negativos aunque falle el código.
- **Migraciones fuera de la API.** Un contenedor las aplica una vez y termina, así varias réplicas no compiten al arrancar.
- **Configuración obligatoria.** Si falta una variable, la API no arranca y dice cuál es.
- **Pool con límite.** Sin él, `database/sql` abre conexiones sin tope y puede agotar las de PostgreSQL.
