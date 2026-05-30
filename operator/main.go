// main.go
// Operator entrypoint — sets up the manager, registers the controller,
// connects to RDS, and starts the reconciliation loop.
 
package main
 
import (
	"flag"
	"os"
 
	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	_ "k8s.io/client-go/plugin/pkg/client/auth"
 
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
 
	opsv1alpha1 "github.com/pawapay/configmirror-operator/api/v1alpha1"
	"github.com/pawapay/configmirror-operator/controllers"
	"github.com/pawapay/configmirror-operator/internal/db"
)
 
var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)
 
func init() {
	// Register core Kubernetes types (Pod, ConfigMap, etc.)
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	// Register our custom CRD types
	utilruntime.Must(opsv1alpha1.AddToScheme(scheme))
}
 
func main() {
	// -------------------------------------------------------
	// CLI flags
	// -------------------------------------------------------
	var (
		metricsAddr          string
		enableLeaderElection bool
		probeAddr            string
		disableDB            bool
	)
 
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080",
		"The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081",
		"The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", true,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.BoolVar(&disableDB, "disable-db", false,
		"Disable RDS persistence. ConfigMaps will still be mirrored but not saved to DB.")
 
	opts := zap.Options{Development: os.Getenv("ENVIRONMENT") == "dev"}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
 
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
 
	// -------------------------------------------------------
	// Connect to RDS (unless disabled)
	// -------------------------------------------------------
	var dbClient *db.Client
 
	if !disableDB {
		setupLog.Info("Connecting to RDS database...")
		var err error
		dbClient, err = db.NewClient()
		if err != nil {
			setupLog.Error(err, "Failed to connect to database. "+
				"Use --disable-db flag to run without DB persistence.")
			os.Exit(1)
		}
		defer dbClient.Close()
 
		setupLog.Info("Running database migrations...")
		if err := dbClient.Migrate(); err != nil {
			setupLog.Error(err, "Database migration failed")
			os.Exit(1)
		}
		setupLog.Info("Database ready")
	} else {
		setupLog.Info("DB persistence disabled (--disable-db flag set)")
	}
 
	// -------------------------------------------------------
	// Create the controller manager
	// -------------------------------------------------------
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		MetricsBindAddress:     metricsAddr,
		Port:                   9443,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "configmirror.ops.pawapay.io",
	})
	if err != nil {
		setupLog.Error(err, "Unable to create manager")
		os.Exit(1)
	}
 
	// -------------------------------------------------------
	// Register the ConfigMirror reconciler
	// -------------------------------------------------------
	if err := (&controllers.ConfigMirrorReconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		DBClient: dbClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Unable to create ConfigMirror controller")
		os.Exit(1)
	}
 
	// -------------------------------------------------------
	// Health checks
	// -------------------------------------------------------
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "Unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "Unable to set up ready check")
		os.Exit(1)
	}
 
	// -------------------------------------------------------
	// Start the manager (blocks until signal received)
	// -------------------------------------------------------
	setupLog.Info("Starting ConfigMirror Operator",
		"metricsAddr", metricsAddr,
		"leaderElection", enableLeaderElection,
		"dbEnabled", !disableDB,
	)
 
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Problem running manager")
		os.Exit(1)
	}
}