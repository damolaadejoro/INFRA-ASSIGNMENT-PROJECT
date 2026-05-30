package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

func (in *ConfigMirrorSpec) DeepCopyInto(out *ConfigMirrorSpec) {
	*out = *in
	if in.TargetNamespaces != nil {
		out.TargetNamespaces = make([]string, len(in.TargetNamespaces))
		copy(out.TargetNamespaces, in.TargetNamespaces)
	}
	in.Selector.DeepCopyInto(&out.Selector)
}

func (in *ConfigMirrorStatus) DeepCopyInto(out *ConfigMirrorStatus) {
	*out = *in
	if in.Conditions != nil {
		out.Conditions = make([]metav1.Condition, len(in.Conditions))
		copy(out.Conditions, in.Conditions)
	}
	if in.MirroredConfigMaps != nil {
		out.MirroredConfigMaps = make([]MirroredConfigMap, len(in.MirroredConfigMaps))
		for i := range in.MirroredConfigMaps {
			in.MirroredConfigMaps[i].DeepCopyInto(&out.MirroredConfigMaps[i])
		}
	}
	if in.LastSyncTime != nil {
		t := *in.LastSyncTime
		out.LastSyncTime = &t
	}
}

func (in *MirroredConfigMap) DeepCopyInto(out *MirroredConfigMap) {
	*out = *in
	if in.TargetNamespaces != nil {
		out.TargetNamespaces = make([]string, len(in.TargetNamespaces))
		copy(out.TargetNamespaces, in.TargetNamespaces)
	}
}
