package handler

// openAPISchemaFragments lists the component schema builders. Every fragment
// owns a disjoint set of schema keys; openAPISchemas merges them.
var openAPISchemaFragments = []func() map[string]interface{}{
	openAPISchemasPart1,
	openAPISchemasPart2,
	openAPISchemasPart3,
	openAPISchemasPart4,
	openAPISchemasPart5,
}

// openAPISchemas assembles the component schema fragments.
func openAPISchemas() map[string]interface{} {
	fragments := make([]map[string]interface{}, 0, len(openAPISchemaFragments))
	for _, build := range openAPISchemaFragments {
		fragments = append(fragments, build())
	}
	return mergeOpenAPIFragments(fragments...)
}

// openAPIComponents assembles the reusable component sections.
func openAPIComponents() map[string]interface{} {
	return map[string]interface{}{
		"securitySchemes": map[string]interface{}{
			"bearerAuth": map[string]interface{}{
				"type":         "http",
				"scheme":       "bearer",
				"bearerFormat": "JWT",
				"description":  "Authenticate with a Bearer Token. Token is obtained via the /api/auth/login endpoint.",
			},
		},
		"schemas": openAPISchemas(),
	}
}
