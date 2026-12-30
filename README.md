# Wallet

Billetera con cuentas, saldos y transferencias en MXN. API en Go y PostgreSQL.

Estado actual: cuentas, transferencias, historial de movimientos y auditoría.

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
| POST | `/v1/transfers` | Transferir entre dos cuentas. Exige la cabecera `Idempotency-Key` |
| GET | `/v1/transfers/{id}` | Consultar una transferencia |
| GET | `/v1/audit-events` | Auditoría paginada. Filtros: `account_id`, `result`, `request_id`, `from` y `to` |
| GET | `/healthz` | Estado del servicio |

Los montos van en centavos: `100000` son 1,000.00 MXN. Las listas paginadas aceptan `limit` (hasta 100) y `cursor`, que recibe el `next_cursor` de la página anterior.

Los errores de estas rutas tienen siempre la misma forma:

```json
{"error": {"code": "INVALID_DATA", "message": "El saldo inicial no puede ser negativo"}}
```

| Estado | Cuándo |
|---|---|
| 400 | JSON mal formado, o falta la clave de idempotencia |
| 404 | La cuenta o la transferencia no existe |
| 409 | Saldo insuficiente |
| 422 | Datos inválidos, o clave de idempotencia ya usada con otros datos |
| 500 | Error inesperado |
| 503 | Servicio ocupado. `Retry-After` indica los segundos de espera |

`Idempotency-Key` es un UUID que genera el cliente una vez por operación y repite en cada reintento. Con la misma clave y los mismos datos, la API devuelve la respuesta original sin mover dinero otra vez, también si fue un 409. Tras un 404, 500 o 503 la clave sigue libre y se puede reintentar con ella.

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
- **Saldos protegidos con `SELECT ... FOR UPDATE`.** La segunda transferencia espera a que termine la primera y lee el saldo ya actualizado. Un `sync.Mutex` solo coordina un proceso; con varias réplicas de la API, no serviría.
- **Bloqueo siempre por ID ascendente.** Dos transferencias cruzadas, A→B y B→A, compiten primero por la misma cuenta y no se esperan en círculo.
- **`READ COMMITTED`.** Basta porque cada decisión depende solo de las dos filas bloqueadas. `SERIALIZABLE` haría falta si una regla dependiera de filas que no se bloquean, como un límite diario sumado del historial, y obligaría a reintentar más.
- **Reintentos con límite.** Ante un deadlock o una espera agotada se repite la transacción completa, hasta tres veces y con una pausa variable. Después responde 503.
- **Tiempos coherentes.** La API no arranca si los tres intentos, con sus esperas (`LOCK_TIMEOUT`) y pausas, no caben en `REQUEST_TIMEOUT`.
- **Idempotencia en la misma transacción.** La clave se inserta al inicio con `ON CONFLICT DO NOTHING` y se confirma junto con la transferencia. Si llegan dos peticiones iguales a la vez, la segunda espera a la primera y repite su resultado. No hay un momento en que exista el dinero movido sin su clave.
- **La clave guarda un hash de los datos validados.** Detecta que se reutilice con otro monto o cuenta, sin depender de los espacios ni del orden del JSON.
- **Auditoría en la misma transacción.** Una transferencia o una cuenta y su evento se guardan juntos o no se guarda ninguno. Si la operación falla, el evento se guarda aparte, después de revertirla.
- **Historial que no se modifica.** Un trigger rechaza cambios y borrados en `movements` y `audit_events`, aunque se intenten desde fuera de la API.
- **Paginación por cursor.** Con `OFFSET`, un movimiento nuevo desplazaría las páginas y repetiría filas.
- **El dominio no conoce GORM ni HTTP.** Las filas de la base y los JSON tienen sus propios tipos.

## Limitaciones

- No hay autenticación: cualquiera puede consultar las cuentas y la auditoría. En producción, la identidad saldría de un token validado y cada persona vería solo sus datos.
- `session_id` es un identificador anónimo que envía el cliente. Agrupa la actividad de un navegador, pero no prueba quién es la persona.
- La lista de cuentas no está paginada.
- Las claves de idempotencia no vencen. En producción se borrarían las viejas, por ejemplo después de unos días.
- La duración auditada de una operación exitosa no incluye la confirmación de la transacción, porque el evento se escribe antes.
