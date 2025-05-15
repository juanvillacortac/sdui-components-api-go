package componentscatalogv1handler

import (
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1/componentscatalogv1connect"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/server"
	"connectrpc.com/vanguard"
)

var options = server.ServiceHandlerOptions()

func RegisterServiceHandler() *vanguard.Service {
	return vanguard.NewService(componentscatalogv1connect.NewComponentsCatalogServiceHandler(handler, options...))
}
