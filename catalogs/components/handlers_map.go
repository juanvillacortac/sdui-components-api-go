// Code generated. DO NOT EDIT UNLESS NECESSARY

package components

import (
	button "bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components/assets/button"
	custom "bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components/assets/custom"
)

func init() {
	ComponentsHandlersMap = map[string]any{
		"custom": custom.ComponentHandler,
		"button":  button.ComponentHandler,
	}
}
