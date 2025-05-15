package componentscatalogv1handler

import (
	"testing"

	componentscatalogv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1"
	"buf.build/go/protovalidate"
	"google.golang.org/protobuf/proto"
)

func TestRequestValidation(t *testing.T) {
	requests := []proto.Message{
		&componentscatalogv1.PingRequest{
			Text: "foo",
		},
	}
	for _, request := range requests {
		if err := protovalidate.Validate(request); err != nil {
			t.Fatalf(`[validation error] %q, got: %v`, request, err)
		}
	}
}
