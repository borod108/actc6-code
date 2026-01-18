package k8sutil

import "os"

// GetWatchNamespace returns the Namespace the operator should be watching for changes
func GetWatchNamespace() (string, error) {
	ns, found := os.LookupEnv("WATCH_NAMESPACE")
	if !found {
		return "", nil
	}
	return ns, nil
}

// GetOperatorNamespace returns the namespace the operator is running in
func GetOperatorNamespace() (string, error) {
	ns, found := os.LookupEnv("POD_NAMESPACE")
	if !found {
		return "default", nil
	}
	return ns, nil
}
