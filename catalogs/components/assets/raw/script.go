package raw

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	if req.Meta == nil {
		req.Meta = make(map[string]any)
	}
	return req.Meta, nil
}
