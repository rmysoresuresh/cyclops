package aws

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"
)

func TestVolumesReleased(t *testing.T) {
	tests := []struct {
		name        string
		volumes     []corev1.UniqueVolumeName
		attachments []runtime.Object
		listError   bool
		released    bool
	}{
		{name: "no EBS volumes", released: true},
		{name: "EBS mount still in use", volumes: []corev1.UniqueVolumeName{"kubernetes.io/csi/ebs.csi.aws.com^vol-123"}},
		{name: "other CSI mount ignored", volumes: []corev1.UniqueVolumeName{"kubernetes.io/csi/other.csi.example^vol-123"}, released: true},
		{name: "EBS attachment still present", attachments: []runtime.Object{&storagev1.VolumeAttachment{ObjectMeta: metav1.ObjectMeta{Name: "old"}, Spec: storagev1.VolumeAttachmentSpec{NodeName: "old-node", Attacher: ebsCSIDriver}}}},
		{name: "replacement attachment ignored", attachments: []runtime.Object{&storagev1.VolumeAttachment{ObjectMeta: metav1.ObjectMeta{Name: "new"}, Spec: storagev1.VolumeAttachmentSpec{NodeName: "new-node", Attacher: ebsCSIDriver}}}, released: true},
		{name: "other driver attachment ignored", attachments: []runtime.Object{&storagev1.VolumeAttachment{ObjectMeta: metav1.ObjectMeta{Name: "other"}, Spec: storagev1.VolumeAttachmentSpec{NodeName: "old-node", Attacher: "other.csi.example"}}}, released: true},
		{name: "attachment list fails closed", listError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := fake.NewSimpleClientset(test.attachments...)
			if test.listError {
				client.PrependReactor("list", "volumeattachments", func(clienttesting.Action) (bool, runtime.Object, error) {
					return true, nil, errors.New("list failed")
				})
			}
			node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "old-node"}, Status: corev1.NodeStatus{VolumesInUse: test.volumes}}
			released, err := (&provider{}).VolumesReleased(context.Background(), node, client)
			if test.listError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, test.released, released)
		})
	}
}
