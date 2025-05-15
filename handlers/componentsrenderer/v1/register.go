package componentsrendererv1handler

import (
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentsrenderer/v1/componentsrendererv1connect"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/server"
	"connectrpc.com/vanguard"
)

var options = server.ServiceHandlerOptions()

func RegisterServiceHandler() *vanguard.Service {
	return vanguard.NewService(componentsrendererv1connect.NewComponentsRendererServiceHandler(handler, options...))
}
