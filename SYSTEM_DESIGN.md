# SYSTEM_DESIGN.md

## Idempotencia & Reprocesamiento
- Se mantiene un conjunto en memoria de elementos ya procesados (hash por día + UTM + campaign). Si llega de nuevo el mismo registro, se ignora o se reemplaza el agregado del día (upsert).
- Para reprocesamiento, se recomienda una etapa `staging` persistente (ej. S3 + compaction) y *checkpoints* de ingesta.

## Particionamiento & Retención
- La entidad base de agregación es **día** + `channel/campaign_id/UTMs`. En almacenamiento duradero (ej. ClickHouse/BigQuery) conviene particionar por **fecha** y clusterizar por `utm/campaign_id`.
- Retención: mantener crudo N días/meses y los agregados de negocio por mayor tiempo.

## Concurrencia & Throughput
- Go routines + worker pools para múltiples canales/CRMs (no implementado aquí por simplicidad). Se sugiere limitar por host con `semaphore`.
- Cliente HTTP con timeouts y reintentos exponenciales.

## Calidad de datos (UTMs ausentes y fallbacks)
- Normalización a lower-case/trim. Si faltan UTMs, se usa `unknown`. Se permite unión relajada (por `campaign` solo, o totalmente `unknown`) para **no perder** ventas.

## Observabilidad
- Logs estructurados con correlación por `X-Request-ID`.
- Endpoint `/_prom` para Prometheus (latencias, conteos HTTP). Agregar histogramas/counters custom en producción.

## Evolución (ecosistema Admira)
- Ingesta → Data Lake (raw/staging) → Transformaciones (dbt/EMR/… ) → API de métricas.
- Contratos de API versionados con JSON Schemas y pruebas contractuales (Pact).

## L&iacute;mites actuales
- Persistencia en memoria (idealmente reemplazar por Postgres/ClickHouse).
- Reglas de `stage` heurísticas — deberían venir normalizadas desde CRM.
- Falta cache y control de versiones de ingesta.
