// api/v1alpha1/configmirror_types.go
// Defines the ConfigMirror CRD schema
// Group:   ops.pawapay.io
// Version: v1alpha1
// Kind:    ConfigMirror

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// -------------------------------------------------------
// SPEC — what the user declares in their YAML
// -------------------------------------------------------

// ConfigMirrorSpec defines the desired state of ConfigMirror
type ConfigMirrorSpec struct {
	// SourceNamespace is where the operator watches for ConfigMaps
	// +kubebuilder:validation:Required
	SourceNamespace string `json:"sourceNamespace"`

	// TargetNamespaces is the list of namespaces to replicate matching ConfigMaps into
	// +kubebuilder:validation:MinItems=1
	TargetNamespaces []string `json:"targetNamespaces"`

	// Selector filters which ConfigMaps to mirror based on labels
	// +kubebuilder:validation:Required
	Selector metav1.LabelSelector `json:"selector"`

	// PersistToDatabase controls whether ConfigMap data is saved to RDS
	// +kubebuilder:default=true
	// +optional
	PersistToDatabase bool `json:"persistToDatabase,omitempty"`
}

// -------------------------------------------------------
// STATUS — what the operator writes back after reconciling
// -------------------------------------------------------

// ConfigMirrorStatus defines the observed state of ConfigMirror
type ConfigMirrorStatus struct {
	// Conditions represent the latest available observations of the object's state
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// MirroredConfigMaps tracks which ConfigMaps have been successfully mirrored
	// +optional
	MirroredConfigMaps []MirroredConfigMap `json:"mirroredConfigMaps,omitempty"`

	// LastSyncTime is the timestamp of the most recent successful sync
	// +optional
	LastSyncTime *metav1.Time `json:"lastSyncTime,omitempty"`

	// ObservedGeneration reflects the generation of the most recently observed spec
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// MirroredConfigMap records one successfully mirrored ConfigMap
type MirroredConfigMap struct {
	// Name of the source ConfigMap
	Name string `json:"name"`

	// SourceNamespace where the ConfigMap lives
	SourceNamespace string `json:"sourceNamespace"`

	// TargetNamespaces where it was mirrored to
	TargetNamespaces []string `json:"targetNamespaces"`

	// PersistedToDatabase indicates if it was saved to RDS
	PersistedToDatabase bool `json:"persistedToDatabase"`
}

// -------------------------------------------------------
// Condition type constants
// -------------------------------------------------------
const (
	// ConditionSynced means the operator has successfully mirrored all matching ConfigMaps
	ConditionSynced = "Synced"

	// ConditionDegraded means one or more operations failed during reconciliation
	ConditionDegraded = "Degraded"

	// ReasonSuccess is used when reconciliation completes without error
	ReasonSuccess = "ReconcileSuccess"

	// ReasonFailed is used when reconciliation encounters an error
	ReasonFailed = "ReconcileFailed"

	// ReasonDBError is used when RDS persistence fails
	ReasonDBError = "DatabaseError"
)

// -------------------------------------------------------
// CRD OBJECT — combines Spec + Status + ObjectMeta
// -------------------------------------------------------

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=cm-mirror
// +kubebuilder:printcolumn:name="Source",type=string,JSONPath=`.spec.sourceNamespace`
// +kubebuilder:printcolumn:name="Targets",type=string,JSONPath=`.spec.targetNamespaces`
// +kubebuilder:printcolumn:name="Synced",type=string,JSONPath=`.status.conditions[?(@.type=="Synced")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// ConfigMirror is the Schema for the configmirrors API
type ConfigMirror struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ConfigMirrorSpec   `json:"spec,omitempty"`
	Status ConfigMirrorStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ConfigMirrorList contains a list of ConfigMirror
type ConfigMirrorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ConfigMirror `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ConfigMirror{}, &ConfigMirrorList{})
}