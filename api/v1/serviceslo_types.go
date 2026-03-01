package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type SLOIndicator struct {
	Metric      string `json:"metric"`
	TotalFilter string `json:"totalFilter"`
	ErrorFilter string `json:"errorFilter,omitempty"`
}

type ServiceSLOSpec struct {
	Service   string       `json:"service"`
	Objective float64      `json:"objective"`
	Window    string       `json:"window"`
	Indicator SLOIndicator `json:"indicator"`
}

type ServiceSLOStatus struct {
	RulesGenerated bool   `json:"rulesGenerated"`
	LastReconciled string `json:"lastReconciled,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type ServiceSLO struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ServiceSLOSpec   `json:"spec,omitempty"`
	Status ServiceSLOStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type ServiceSLOList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ServiceSLO `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ServiceSLO{}, &ServiceSLOList{})
}
