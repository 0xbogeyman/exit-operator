package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/controllers"
	"github.com/0xbogeyman/exit-operator/pkg/dashboard"
	"github.com/0xbogeyman/exit-operator/pkg/security"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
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
	var dashboardAddress string

	flag.StringVar(&metricsAddress, "metrics-bind-address", ":8080", "Address for the metrics endpoint; use 0 to disable.")
	flag.StringVar(&healthAddress, "health-probe-bind-address", ":8081", "Address for health and readiness probes.")
	flag.BoolVar(&leaderElection, "leader-elect", true, "Enable leader election using a Kubernetes Lease.")
	flag.StringVar(&dashboardAddress, "dashboard-bind-address", ":8082", "Address for the read-only dashboard API; use 0 to disable.")
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	config := ctrl.GetConfigOrDie()
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return fmt.Errorf("create Kubernetes discovery client: %w", err)
	}
	serverVersion, err := discoveryClient.ServerVersion()
	if err != nil {
		return fmt.Errorf("read Kubernetes server version: %w", err)
	}
	if err := validateKubernetesServerVersion(serverVersion.Major, serverVersion.Minor); err != nil {
		return err
	}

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

	manager, err := ctrl.NewManager(config, ctrl.Options{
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

	if dashboardAddress != "0" {
		dashboardClientForToken := func(token string) (client.Client, error) {
			userConfig := rest.CopyConfig(config)
			userConfig.BearerToken = token
			userConfig.BearerTokenFile = ""
			userConfig.Username = ""
			userConfig.Password = ""
			userConfig.AuthProvider = nil
			userConfig.ExecProvider = nil
			userConfig.Impersonate = rest.ImpersonationConfig{}
			return client.New(userConfig, client.Options{Scheme: scheme})
		}
		if err := manager.Add(&dashboard.Server{
			ClientForToken: dashboardClientForToken,
			Address:        dashboardAddress,
			Namespace:      namespace,
		}); err != nil {
			return fmt.Errorf("register dashboard server: %w", err)
		}
	}

	if err := manager.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return fmt.Errorf("register liveness check: %w", err)
	}
	if err := manager.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return fmt.Errorf("register readiness check: %w", err)
	}

	return manager.Start(ctrl.SetupSignalHandler())
}

func validateKubernetesServerVersion(major, minor string) error {
	if major != "1" {
		return fmt.Errorf("Build 0073 requires Kubernetes 1.34.x for its OCP 4.21.x runtime target; cluster reports major version %q", major)
	}
	minorNumber, err := strconv.Atoi(strings.TrimSuffix(minor, "+"))
	if err != nil {
		return fmt.Errorf("cannot parse Kubernetes server minor version %q: %w", minor, err)
	}
	if minorNumber != 34 {
		return fmt.Errorf("Build 0073 supports Kubernetes 1.34.x (OCP 4.21.x) only; cluster reports 1.%s. OCP 4.22.x uses Kubernetes 1.35 and requires the separate controller-runtime v0.23.x build", minor)
	}
	return nil
}

