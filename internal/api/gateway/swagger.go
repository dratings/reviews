package gateway

import (
	_ "embed"
	"net/http"
)

//go:embed reviews/v1/reviews.swagger.json
var swaggerSpec []byte

const swaggerPage = `<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <title>Reviews API</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
  <script>SwaggerUIBundle({ url: "/swagger/reviews.swagger.json", dom_id: "#swagger-ui" });</script>
</body>
</html>`

func swaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(swaggerPage))
}

func swaggerJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(swaggerSpec)
}
