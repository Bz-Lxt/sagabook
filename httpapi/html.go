package httpapi

// fallbackHTML 是 embed 失败时的兜底运维页。
const fallbackHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>sagabook</title>
<style>body{font-family:ui-sans-serif,system-ui;margin:32px;background:#0f172a;color:#e2e8f0}
h1{font-size:22px}a{color:#7dd3fc}</style></head>
<body><h1>sagabook 运维页</h1><p><a href="/health">/health</a> · <a href="/v1/sagas">/v1/sagas</a> · <a href="/v1/stats">/v1/stats</a></p></body></html>`
