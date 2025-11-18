package securedaccess

import (
	"strconv"

	corev1 "k8s.io/api/core/v1"

	skupperv2alpha1 "github.com/skupperproject/skupper/pkg/apis/skupper/v2alpha1"
)

type ManualAccessType struct {
	manager     *SecuredAccessManager
	clusterHost string
}

func newManualAccess(m *SecuredAccessManager, clusterHost string) AccessType {
	return &ManualAccessType{
		manager:     m,
		clusterHost: clusterHost,
	}
}

func (o *ManualAccessType) RealiseAndResolve(access *skupperv2alpha1.SecuredAccess, svc *corev1.Service) ([]skupperv2alpha1.Endpoint, error) {
	var endpoints []skupperv2alpha1.Endpoint
	for _, port := range access.Spec.Ports {
		endpoints = append(endpoints, skupperv2alpha1.Endpoint{
			Name: port.Name,
			Host: o.clusterHost,
			Port: strconv.Itoa(port.Port),
		})
	}

	return endpoints, nil
}
