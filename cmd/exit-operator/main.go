package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/controllers"
	"github.com/0xbogeyman/exit-operator/pkg/security"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Exit Operator manager failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var metricsAddress string
	var healthAddress string
	var leaderElection bool

	flag.StringVar(&metricsAddress, "metrics-bind-address", ":8080", "Address for the metrics endpoint; use 0 to disable.")
	flag.StringVar(&healthAddress, "health-probe-bind-address", ":8081", "Address for health and readiness probes.")
	flag.BoolVar(&leaderElection, "leader-elect", true, "Enable leader election using a Kubernetes Lease.")
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return fmt.Errorf("register Kubernetes API scheme: %w", err)
	}
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		return fmt.Errorf("register Exit Operator API scheme: %w", err)
	}

	namespace := os.Getenv("POD_NAMESPACE")
	if namespace == "" {
		namespace = security.RuntimeNamespace
	}

	manager, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Cache: cache.Options{
			DefaultNamespaces: map[string]cache.Config{namespace: {}},
		},
		Metrics:                 metricsserver.Options{BindAddress: metricsAddress},
		HealthProbeBindAddress:  healthAddress,
		LeaderElection:          leaderElection,
		LeaderElectionID:        "tools.kerketta.org",
		LeaderElectionNamespace: namespace,
	})
	if err != nil {
		return fmt.Errorf("create controller manager: %w", err)
	}

	reconciler := &controllers.TransferSessionReconciler{Client: manager.GetClient()}
	if err := reconciler.SetupWithManager(manager); err != nil {
		return fmt.Errorf("register TransferSession reconciler: %w", err)
	}

	if err := manager.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return fmt.Errorf("register liveness check: %w", err)
	}
	if err := manager.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return fmt.Errorf("register readiness check: %w", err)
	}

	return manager.Start(ctrl.SetupSignalHandler())
}
