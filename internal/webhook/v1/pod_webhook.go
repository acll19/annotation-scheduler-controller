/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// nolint:unused
// log is for logging in this package.
var podlog = logf.Log.WithName("pod-resource")

// SetupPodWebhookWithManager registers the webhook for Pod in the manager.
func SetupPodWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).For(&corev1.Pod{}).
		WithDefaulter(&PodCustomDefaulter{
			client:   mgr.GetClient(),
			recorder: mgr.GetEventRecorderFor("pod-webhook"),
		}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-pod,mutating=true,failurePolicy=fail,sideEffects=None,groups="",resources=pods,verbs=create;update,versions=v1,name=asch-v1.kb.io,admissionReviewVersions=v1

// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch;update
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch;update

// PodCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind Pod when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type PodCustomDefaulter struct {
	client   client.Client
	recorder record.EventRecorder
}

var _ webhook.CustomDefaulter = &PodCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind Pod.
func (d *PodCustomDefaulter) Default(_ context.Context, obj runtime.Object) error {
	pod, ok := obj.(*corev1.Pod)
	if !ok {
		return fmt.Errorf("expected an Pod object but got %T", obj)
	}
	podlog.Info("Defaulting for Pod", "name", pod.GetName())

	var namespace corev1.Namespace
	err := d.client.Get(context.Background(), client.ObjectKey{
		Name: pod.GetNamespace(),
	}, &namespace)

	if err != nil {
		err = fmt.Errorf("error fetching pod namespace "+pod.GetNamespace()+". Message: %w", err)

		defaultNs := &corev1.Namespace{}
		defaultNs.Name = "default"
		d.recorder.Event(defaultNs, corev1.EventTypeWarning, "FetchNamespaceError",
			fmt.Sprintf("failed to fetch namespace %s: %v", pod.GetNamespace(), err))

		podlog.Error(err, "event recorded in the default namespace")
		return err
	}

	nsAnnotations := namespace.GetAnnotations()
	if nodeSelector, ok := nsAnnotations["scheduler.aca.com/node-selector"]; ok {
		labelKeyValue := strings.Split(nodeSelector, "=")
		if pod.Spec.NodeSelector == nil {
			pod.Spec.NodeSelector = make(map[string]string)
		}

		pod.Spec.NodeSelector[labelKeyValue[0]] = labelKeyValue[1]
		msg := fmt.Sprintf("assigned node selector %s to pod %s", nodeSelector, pod.GetName())
		podlog.Info(msg)
		d.recorder.Event(&namespace, corev1.EventTypeNormal, "AssignNodeSelector", msg)
	}

	return nil
}
