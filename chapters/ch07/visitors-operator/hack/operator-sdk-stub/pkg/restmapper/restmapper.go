package restmapper

import (
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/rest"
)

// NewDynamicRESTMapper returns a dynamic REST mapper
func NewDynamicRESTMapper(c *rest.Config) (meta.RESTMapper, error) {
	return nil, nil
}
