-- name: UpsertAnalysisContent :one
INSERT INTO analysis_content (
    signature,
    entity_addr,
    scope,
    locale,
    model,
    title,
    markdown,
    refs,
    trace,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (signature) DO UPDATE SET
    entity_addr = EXCLUDED.entity_addr,
    scope = EXCLUDED.scope,
    locale = EXCLUDED.locale,
    model = EXCLUDED.model,
    title = EXCLUDED.title,
    markdown = EXCLUDED.markdown,
    refs = EXCLUDED.refs,
    trace = EXCLUDED.trace,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING
    signature,
    entity_addr,
    scope,
    locale,
    model,
    title,
    markdown,
    refs,
    trace,
    status,
    created_at,
    updated_at;

-- name: UpsertChartAnalysis :exec
INSERT INTO chart_analysis (
    chart_id,
    entity_addr,
    scope,
    year,
    month,
    day,
    hour,
    signature
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (chart_id, entity_addr, scope, year, month, day, hour) DO UPDATE SET
    signature = EXCLUDED.signature,
    updated_at = now();

-- name: GetAnalysisBySignature :one
SELECT
    c.signature,
    ca.chart_id,
    c.entity_addr,
    c.scope,
    ca.year,
    ca.month,
    ca.day,
    ca.hour,
    c.locale,
    c.model,
    c.title,
    c.markdown,
    c.refs,
    c.trace,
    c.status,
    c.created_at,
    c.updated_at
FROM analysis_content c
LEFT JOIN chart_analysis ca ON ca.signature = c.signature
WHERE c.signature = $1
ORDER BY ca.updated_at DESC NULLS LAST
LIMIT 1;

-- name: GetAnalysisForChart :many
SELECT
    c.signature,
    ca.chart_id,
    c.entity_addr,
    c.scope,
    ca.year,
    ca.month,
    ca.day,
    ca.hour,
    c.locale,
    c.model,
    c.title,
    c.markdown,
    c.refs,
    c.trace,
    c.status,
    c.created_at,
    c.updated_at
FROM chart_analysis ca
JOIN analysis_content c ON c.signature = ca.signature
WHERE ca.chart_id = $1
  AND ($2 = '' OR ca.entity_addr = $2)
  AND ($3 = '' OR ca.scope = $3)
  AND ($4 = 0 OR ca.year = $4)
  AND ($5 = 0 OR ca.month = $5)
  AND ($6 = 0 OR ca.day = $6)
  AND ($7 = 0 OR ca.hour = $7)
  AND ($8 = '' OR c.status = $8)
ORDER BY ca.entity_addr, ca.scope, c.signature;
