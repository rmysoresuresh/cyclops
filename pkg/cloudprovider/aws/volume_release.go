package aws

import (
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const ebsCSIDriver = "ebs.csi.aws.com"

// VolumesReleased checks whether EBS CSI mounts and attachments have cleared.
func (p *provider) VolumesReleased(ctx context.Context, node *corev1.Node, kubeClient kubernetes.Interface) (bool, error) {
	for _, volume := range node.Status.VolumesInUse {
		if strings.HasPrefix(string(volume), "kubernetes.io/csi/"+ebsCSIDriver+"^") {
			return false, nil
		}
	}

	attachments, err := kubeClient.StorageV1().VolumeAttachments().List(ctx, metav1.ListOptions{})
	if err != nil {
		return false, err
	}
	for _, attachment := range attachments.Items {
		if attachment.Spec.Attacher == ebsCSIDriver && attachment.Spec.NodeName == node.Name {
			return false, nil
		}
	}
	return true, nil
}
