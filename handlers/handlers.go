package handlers

import (
	componentscatalogv1handler "bitbucket.org/bakingthecookie/sdui-components-api-go/handlers/componentscatalog/v1"
	componentsrendererv1handler "bitbucket.org/bakingthecookie/sdui-components-api-go/handlers/componentsrenderer/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/server"
)

var RegisterServicesFns = []server.RegisterServiceFn{
	componentsrendererv1handler.RegisterServiceHandler,
	componentscatalogv1handler.RegisterServiceHandler,
}
