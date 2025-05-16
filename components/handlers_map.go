// Code generated. DO NOT EDIT UNLESS NECESSARY

package components

import (
	button "bitbucket.org/bakingthecookie/sdui-components-api-go/components/catalog/button"
	test "bitbucket.org/bakingthecookie/sdui-components-api-go/components/catalog/test"
)

func init() {
	ComponentsHandlersMap = map[string]any{
		"button": button.ComponentHandler,
		"test":   test.ComponentHandler,
	}
}
