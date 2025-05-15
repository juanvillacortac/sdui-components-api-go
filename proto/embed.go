package proto

import _ "embed"

//go:embed generated/apidocs.swagger.json
var SwaggerJsonDoc []byte
