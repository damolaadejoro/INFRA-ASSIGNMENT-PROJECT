// controllers/configmirror_controller.go
// The reconciler watches ConfigMirror CRs and:
//   1. Lists ConfigMaps in sourceNamespace matching the label selector
//   2. Copies each ConfigMap into every targetNamespace
//   3. Persists each ConfigMap's data to RDS
//   4. Updates the ConfigMirror status with sync results

package controllers

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	opsv1alpha1 "github.com/pawapay/configmirror-operator/api/v1alpha1"
	"github.com/pawapay/configmirror-operator/internal/db"
)

const (
	// Finalizer ensures we clean up mirrored ConfigMaps when the CR is deleted
	configMirrorFinalizer = "ops.pawapay.io/configmirror-finalizer"

	// Label added to every mirrored ConfigMap so we can identify them
	managedByLabel = "ops.pawapay.io/managed-by"
	mirrorNameLabel = "ops.pawapay.io/mirror-name"

	// How often to re-sync even if no events occurred
	requeueAfter = 5 * time.Minute
)

// ConfigMirrorReconciler reconciles ConfigMirror objects
type ConfigMirrorReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	DBClient *db.Client // nil if DB persistence is disabled
}

// +kubebuilder:rbac:groups=ops.pawapay.io,resources=configmirrors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ops.pawapay.io,resources=configmirrors/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ops.pawapay.io,resources=configmirrors/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch

// Reconcile is the main reconciliation loop.
// It is called whenever a ConfigMirror CR or a watched ConfigMap changes.
func (r *ConfigMirrorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("configmirror", req.NamespacedName)
	logger.Info("Starting reconciliation")

	// -------------------------------------------------------
	// 1. Fetch the ConfigMirror CR
	// -------------------------------------------------------
	mirror := &opsv1alpha1.ConfigMirror{}
	if err := r.Get(ctx, req.NamespacedName, mirror); err != nil {
		if errors.IsNotFound(err) {
			// CR was deleted — nothing to do (finalizer handles cleanup)
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("failed to get ConfigMirror: %w", err)
	}

	// -------------------------------------------------------
	// 2. Handle deletion via finalizer
	// -------------------------------------------------------
	if mirror.DeletionTimestamp != nil {
		if controllerutil.ContainsFinalizer(mirror, configMirrorFinalizer) {
			logger.Info("ConfigMirror is being deleted — cleaning up mirrored ConfigMaps")
			if err := r.cleanupMirroredConfigMaps(ctx, mirror); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(mirror, configMirrorFinalizer)
			if err := r.Update(ctx, mirror); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// -------------------------------------------------------
	// 3. Add finalizer if missing
	// -------------------------------------------------------
	if !controllerutil.ContainsFinalizer(mirror, configMirrorFinalizer) {
		controllerutil.AddFinalizer(mirror, configMirrorFinalizer)
		if err := r.Update(ctx, mirror); err != nil {
			return ctrl.Result{}, err
		}
	}

	// -------------------------------------------------------
	// 4. List ConfigMaps in sourceNamespace matching selector
	// -------------------------------------------------------
	selector, err := metav1.LabelSelectorAsSelector(&mirror.Spec.Selector)
	if err != nil {
		return r.setDegraded(ctx, mirror, opsv1alpha1.ReasonFailed,
			fmt.Sprintf("Invalid label selector: %v", err))
	}

	sourceConfigMaps := &corev1.ConfigMapList{}
	if err := r.List(ctx, sourceConfigMaps,
		client.InNamespace(mirror.Spec.SourceNamespace),
		client.MatchingLabelsSelector{Selector: selector},
	); err != nil {
		return r.setDegraded(ctx, mirror, opsv1alpha1.ReasonFailed,
			fmt.Sprintf("Failed to list ConfigMaps in %s: %v", mirror.Spec.SourceNamespace, err))
	}

	logger.Info("Found source ConfigMaps",
		"count", len(sourceConfigMaps.Items),
		"sourceNamespace", mirror.Spec.SourceNamespace,
	)

	// -------------------------------------------------------
	// 5. Mirror each ConfigMap to each target namespace
	// -------------------------------------------------------
	var mirroredList []opsv1alpha1.MirroredConfigMap
	var reconcileErrors []string

	for _, sourceCM := range sourceConfigMaps.Items {
		mirrored := opsv1alpha1.MirroredConfigMap{
			Name:            sourceCM.Name,
			SourceNamespace: sourceCM.Namespace,
		}

		for _, targetNS := range mirror.Spec.TargetNamespaces {
			if err := r.mirrorConfigMap(ctx, &sourceCM, targetNS, mirror); err != nil {
				logger.Error(err, "Failed to mirror ConfigMap",
					"configmap", sourceCM.Name,
					"targetNamespace", targetNS,
				)
				reconcileErrors = append(reconcileErrors,
					fmt.Sprintf("mirror %s → %s: %v", sourceCM.Name, targetNS, err))
				continue
			}
			mirrored.TargetNamespaces = append(mirrored.TargetNamespaces, targetNS)
			logger.Info("Mirrored ConfigMap", "name", sourceCM.Name, "targetNamespace", targetNS)
		}

		// -------------------------------------------------------
		// 6. Persist ConfigMap data to RDS (if enabled and DB available)
		// -------------------------------------------------------
		if mirror.Spec.PersistToDatabase && r.DBClient != nil {
			for _, targetNS := range mirrored.TargetNamespaces {
				if err := r.DBClient.UpsertConfigMap(
					sourceCM.Name,
					sourceCM.Namespace,
					targetNS,
					sourceCM.Data,
					mirror.Name,
					mirror.Namespace,
				); err != nil {
					logger.Error(err, "Failed to persist ConfigMap to RDS",
						"configmap", sourceCM.Name)
					reconcileErrors = append(reconcileErrors,
						fmt.Sprintf("db persist %s: %v", sourceCM.Name, err))
				} else {
					mirrored.PersistedToDatabase = true
				}
			}
		}

		mirroredList = append(mirroredList, mirrored)
	}

	// -------------------------------------------------------
	// 7. Update status
	// -------------------------------------------------------
	now := metav1.Now()
	mirror.Status.MirroredConfigMaps = mirroredList
	mirror.Status.LastSyncTime = &now
	mirror.Status.ObservedGeneration = mirror.Generation

	if len(reconcileErrors) > 0 {
		return r.setDegraded(ctx, mirror, opsv1alpha1.ReasonFailed,
			fmt.Sprintf("%d error(s) during sync: %v", len(reconcileErrors), reconcileErrors[0]))
	}

	return r.setSynced(ctx, mirror)
}

// -------------------------------------------------------
// mirrorConfigMap creates or updates a ConfigMap in targetNS
// -------------------------------------------------------
func (r *ConfigMirrorReconciler) mirrorConfigMap(
	ctx context.Context,
	source *corev1.ConfigMap,
	targetNS string,
	mirror *opsv1alpha1.ConfigMirror,
) error {
	// Build the target ConfigMap
	target := &corev1.ConfigMap{}
	namespacedName := types.NamespacedName{
		Name:      source.Name,
		Namespace: targetNS,
	}

	// Check if it already exists
	err := r.Get(ctx, namespacedName, target)
	if errors.IsNotFound(err) {
		// CREATE
		newCM := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      source.Name,
				Namespace: targetNS,
				Labels:    r.buildLabels(source, mirror),
				Annotations: map[string]string{
					"ops.pawapay.io/source-namespace": source.Namespace,
					"ops.pawapay.io/mirror-cr":        mirror.Name,
					"ops.pawapay.io/last-synced":      time.Now().UTC().Format(time.RFC3339),
				},
			},
			Data:       source.Data,
			BinaryData: source.BinaryData,
		}
		return r.Create(ctx, newCM)
	}
	if err != nil {
		return fmt.Errorf("failed to get target ConfigMap: %w", err)
	}

	// UPDATE — only if data has changed
	if !configMapsEqual(source, target) {
		target.Data = source.Data
		target.BinaryData = source.BinaryData
		target.Labels = r.buildLabels(source, mirror)
		if target.Annotations == nil {
			target.Annotations = map[string]string{}
		}
		target.Annotations["ops.pawapay.io/last-synced"] = time.Now().UTC().Format(time.RFC3339)
		return r.Update(ctx, target)
	}

	return nil // nothing to do
}

// -------------------------------------------------------
// cleanupMirroredConfigMaps deletes all ConfigMaps this CR created
// -------------------------------------------------------
func (r *ConfigMirrorReconciler) cleanupMirroredConfigMaps(
	ctx context.Context,
	mirror *opsv1alpha1.ConfigMirror,
) error {
	for _, targetNS := range mirror.Spec.TargetNamespaces {
		cmList := &corev1.ConfigMapList{}
		if err := r.List(ctx, cmList,
			client.InNamespace(targetNS),
			client.MatchingLabels{mirrorNameLabel: mirror.Name},
		); err != nil {
			return fmt.Errorf("failed to list managed ConfigMaps in %s: %w", targetNS, err)
		}
		for _, cm := range cmList.Items {
			cmCopy := cm
			if err := r.Delete(ctx, &cmCopy); err != nil && !errors.IsNotFound(err) {
				return fmt.Errorf("failed to delete ConfigMap %s/%s: %w", targetNS, cm.Name, err)
			}
		}
	}
	return nil
}

// -------------------------------------------------------
// Status helpers
// -------------------------------------------------------
func (r *ConfigMirrorReconciler) setSynced(
	ctx context.Context,
	mirror *opsv1alpha1.ConfigMirror,
) (ctrl.Result, error) {
	mirror.Status.Conditions = []metav1.Condition{
		{
			Type:               opsv1alpha1.ConditionSynced,
			Status:             metav1.ConditionTrue,
			Reason:             opsv1alpha1.ReasonSuccess,
			Message:            "All ConfigMaps mirrored successfully",
			LastTransitionTime: metav1.Now(),
			ObservedGeneration: mirror.Generation,
		},
	}
	if err := r.Status().Update(ctx, mirror); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: requeueAfter}, nil
}

func (r *ConfigMirrorReconciler) setDegraded(
	ctx context.Context,
	mirror *opsv1alpha1.ConfigMirror,
	reason, message string,
) (ctrl.Result, error) {
	mirror.Status.Conditions = []metav1.Condition{
		{
			Type:               opsv1alpha1.ConditionDegraded,
			Status:             metav1.ConditionTrue,
			Reason:             reason,
			Message:            message,
			LastTransitionTime: metav1.Now(),
			ObservedGeneration: mirror.Generation,
		},
	}
	if err := r.Status().Update(ctx, mirror); err != nil {
		return ctrl.Result{}, err
	}
	// Requeue after 30s on error so we retry
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

// -------------------------------------------------------
// Utility helpers
// -------------------------------------------------------
func (r *ConfigMirrorReconciler) buildLabels(
	source *corev1.ConfigMap,
	mirror *opsv1alpha1.ConfigMirror,
) map[string]string {
	// Start with source labels so selector-based queries still work
	merged := make(map[string]string)
	for k, v := range source.Labels {
		merged[k] = v
	}
	// Add our managed-by markers
	merged[managedByLabel] = "configmirror-operator"
	merged[mirrorNameLabel] = mirror.Name
	return merged
}

func configMapsEqual(a, b *corev1.ConfigMap) bool {
	if len(a.Data) != len(b.Data) {
		return false
	}
	for k, v := range a.Data {
		if b.Data[k] != v {
			return false
		}
	}
	return true
}

// -------------------------------------------------------
// SetupWithManager wires the controller into the manager
// and sets up watches
// -------------------------------------------------------
func (r *ConfigMirrorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		// Primary resource: watch ConfigMirror CRs
		For(&opsv1alpha1.ConfigMirror{}).
		// Secondary resource: watch ConfigMaps we manage in target namespaces
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}

// labelsAsSelector converts a map to a labels.Selector
func labelsAsSelector(m map[string]string) labels.Selector {
	return labels.SelectorFromSet(labels.Set(m))
}