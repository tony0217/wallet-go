# Wallet

Billetera con cuentas, saldos y transferencias en MXN. API en Go y PostgreSQL.

Estado actual: cuentas, historial de movimientos y auditoría. Las transferencias todavía no están.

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

## API

| Método | Ruta | Uso |
|---|---|---|
| POST | `/v1/accounts` | Crear una cuenta con saldo inicial |
| GET | `/v1/accounts` | Listar cuentas |
| GET | `/v1/accounts/{id}` | Consultar una cuenta y su saldo |
| GET | `/v1/accounts/{id}/movements` | Historial paginado |
| GET | `/v1/audit-events` | Auditoría paginada. Filtros: `account_id`, `result`, `request_id`, `from` y `to` |
| GET | `/healthz` | Estado del servicio |

Los montos van en centavos: `100000` son 1,000.00 MXN. Las listas paginadas aceptan `limit` (hasta 100) y `cursor`, que recibe el `next_cursor` de la página anterior.

Los errores de estas rutas tienen siempre la misma forma:

```json
{"error": {"code": "INVALID_DATA", "message": "El saldo inicial no puede ser negativo"}}
```

Cada respuesta incluye `X-Request-ID`. Con ese valor se encuentra la petición en los logs y en la auditoría.

## Datos de prueba

```powershell
docker compose run --rm --build seed
```

Crea tres cuentas de demostración, cada una con su saldo inicial registrado como movimiento `initial_deposit`. Se puede repetir: solo crea las que falten y no cambia las existentes.

## Probar

Las pruebas usan otro servidor, `db-test`, que vive en memoria y nunca toca los datos de desarrollo. Cada prueba recibe su propia base, así que pueden correr a la vez sin limpiar tablas.

```powershell
docker compose run --rm tools go test -race ./...
```

Si cambias una migración que ya se aplicó, recrea ese servidor antes de probar:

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
  internal/domain/     entidades, reglas y errores de negocio
  internal/httpapi/    rutas y respuestas HTTP
  internal/postgres/   repositorio, transacciones y conexión a PostgreSQL
  internal/seed/       cuentas de demostración
  internal/service/    casos de uso
  internal/testdb/     una base por prueba
  migrations/          esquema en SQL versionado
```

## Decisiones técnicas

- **Dinero en centavos (`BIGINT`).** Los decimales de punto flotante pierden precisión.
- **La base también protege el saldo.** Un `CHECK` impide saldos negativos aunque falle el código.
- **Migraciones fuera de la API.** Un contenedor las aplica una vez y termina, así varias réplicas no compiten al arrancar.
- **Configuración obligatoria.** Si falta una variable, la API no arranca y dice cuál es.
- **Pool con límite.** Sin él, `database/sql` abre conexiones sin tope y puede agotar las de PostgreSQL.
- **Auditoría en la misma transacción.** Una cuenta y su evento se guardan juntos o no se guarda ninguno. Si la operación falla, el evento se guarda aparte, después de revertirla.
- **Historial que no se modifica.** Un trigger rechaza cambios y borrados en `movements` y `audit_events`, aunque se intenten desde fuera de la API.
- **Paginación por cursor.** Con `OFFSET`, un movimiento nuevo desplazaría las páginas y repetiría filas.
- **El dominio no conoce GORM ni HTTP.** Las filas de la base y los JSON tienen sus propios tipos.

## Limitaciones

- No hay autenticación: cualquiera puede consultar las cuentas y la auditoría. En producción, la identidad saldría de un token validado y cada persona vería solo sus datos.
- `session_id` es un identificador anónimo que envía el cliente. Agrupa la actividad de un navegador, pero no prueba quién es la persona.
- La lista de cuentas no está paginada.
- La duración auditada de una operación exitosa no incluye la confirmación de la transacción, porque el evento se escribe antes.
