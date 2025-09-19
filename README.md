# Admira — Prueba Técnica (Go ETL)

Servicio en Go que **ingesta** datos de Ads y CRM (Mocky), **transforma** y **expone** métricas por API REST.
Incluye Docker, docker-compose, logging con correlación (X-Request-ID), idempotencia básica y tests de la capa de transformación.

## 🚀 Cómo ejecutar (Windows + Git Bash)

1. **Descarga** este ZIP y descomprímelo en: `C:\proyecto de prueba\admira-go-etl\admira-go-etl`
2. Abre **Git Bash** y ve a la carpeta:
   ```bash
   cd "/c/proyecto de prueba/admira-go-etl/admira-go-etl"
   cp .env.example .env   # ya incluye tus URLs Mocky
   docker compose up --build
   ```
3. Prueba **readiness**:
   ```bash
   curl -i http://localhost:8080/readyz
   ```

> Si `docker compose` falla porque no se reconoce, instala Docker Desktop (incluye Compose).

## 🔧 Endpoints

- `POST /ingest/run?since=YYYY-MM-DD`
  - Descarga de `ADS_API_URL` y `CRM_API_URL`, deduplica e inserta/actualiza agregados.
  - Ejemplo:
    ```bash
    curl -X POST "http://localhost:8080/ingest/run?since=2025-08-01"
    ```

- `GET /metrics/channel?from=YYYY-MM-DD&to=YYYY-MM-DD&channel=google_ads&limit=50&offset=0`
  - Filtros extra: `campaign_id`, `utm_campaign`, `utm_source`, `utm_medium`.
  - Ejemplo:
    ```bash
    curl "http://localhost:8080/metrics/channel?from=2025-08-01&to=2025-12-31&channel=google_ads"
    ```

- `GET /metrics/funnel?from=YYYY-MM-DD&to=YYYY-MM-DD&utm_campaign=back_to_school&limit=50&offset=0`
  - Ejemplo:
    ```bash
    curl "http://localhost:8080/metrics/funnel?from=2025-08-01&to=2025-12-31&utm_campaign=camp"
    ```

- `POST /export/run?date=YYYY-MM-DD`
  - Hace POST al `SINK_URL` con header `X-Signature: HMAC_SHA256(body, SINK_SECRET)`.
  - Incluye un **mock-sink** en docker-compose para pruebas locales.
  - Ejemplo:
    ```bash
    curl -X POST "http://localhost:8080/export/run?date=2025-08-01"
    ```

- Observabilidad:
  - `GET /healthz` → `ok`
  - `GET /readyz` → `ready` cuando el servicio está listo
  - `GET /_prom` → métricas Prometheus (opc.)

## 🧪 Tests (transformación)
```bash
docker run --rm -v "$PWD":/src -w /src golang:1.22 go test ./... -v
# o si tienes Go instalado:
go test ./... -v
```

## 🗂️ Estructura
```
cmd/
  api/     # servidor principal
  sink/    # mock sink que recibe exportaciones (valida HMAC)
internal/
  api/     # modelos, rutas, handlers y middlewares
  etl/     # ingest (HTTP + retry/backoff) y transform (join + métricas)
  export/  # cliente HMAC para exportar
  obs/     # logger
```

## 📄 .env
Incluye valores listos (tus URLs). Puedes editarlos:
```
ADS_API_URL=...
CRM_API_URL=...
SINK_URL=http://mock-sink:9090/collect
SINK_SECRET=admira_secret_example
PORT=8080
LOG_LEVEL=info
```

## ✅ Hecho vs. Pendiente
- ✅ Ingesta con timeout, reintentos exponenciales e idempotencia básica
- ✅ Transformación con limpieza de fechas y *fallbacks* UTM
- ✅ Cálculo de CPC, CPA, CVR1, CVR2 y ROAS (con protección ÷0)
- ✅ Endpoints de métricas con filtros + paginación (limit/offset)
- ✅ Export con HMAC → `mock-sink`
- ✅ Logging estructurado + `X-Request-ID`
- ✅ Tests unitarios de transformación
- ✅ Dockerfile + docker-compose + `.env.example`
- ⚠️ Persistencia en memoria (se reinicia al recrear contenedor)
- ⚠️ Reglas de clasificación de `stage` heurísticas (ajustar a tu CRM real)

## 🐛 Tips de depuración
- Ver logs en los últimos 5 minutos y filtrar por “ready” o “http”:
  ```bash
  docker compose logs --since=5m admira-go-etl | grep -i http
  docker compose logs --since=5m admira-go-etl | grep -i ready
  ```
- Probar el sink local:
  ```bash
  curl -i http://localhost:9090/collect -X POST -H "X-Signature: fake" --data '[]'
  ```

## 📌 Suposiciones
- `leads` = registros CRM en etapas tempranas (lead/new/mql/...); `opportunities` = opportunity/qualified; `closed_won` = closed_won.
- Join por `utm_campaign/utm_source/utm_medium` con **fallbacks**: si faltan, se usa “unknown” para evitar perder señal.
- Las fechas CRM usan `created_at` (día UTC).

## 📚 Ejemplos rápidos
```bash
# 1) Ingesta del periodo
curl -X POST "http://localhost:8080/ingest/run?since=2025-08-01"

# 2) Métricas por canal
curl "http://localhost:8080/metrics/channel?from=2025-08-01&to=2025-12-31&channel=google_ads"

# 3) Embudo por campaña
curl "http://localhost:8080/metrics/funnel?from=2025-08-01&to=2025-12-31&utm_campaign=camp"

# 4) Export del día
curl -X POST "http://localhost:8080/export/run?date=2025-08-01"
```
