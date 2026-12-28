// Copyright 2016-2017 Amazon.com, Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package main

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-node-termination-handler/pkg/config"
	"github.com/aws/aws-node-termination-handler/pkg/interruptioneventstore"
	"github.com/aws/aws-node-termination-handler/pkg/monitor"
	"github.com/aws/aws-node-termination-handler/pkg/node"
	h "github.com/aws/aws-node-termination-handler/pkg/test"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/kubectl/pkg/drain"
)

const (
	testNodeName = "NAME"
	testEventID  = "instance-event-1"
)

// startOnLabeledNode runs the startup label handling on a node that was cordoned and labeled 10 minutes ago
func startOnLabeledNode(t *testing.T, uptimeSeconds int64) (*interruptioneventstore.Store, *v1.Node) {
	client := fake.NewSimpleClientset(&v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: testNodeName,
			Labels: map[string]string{
				node.ActionLabelKey:     node.UncordonAfterRebootLabelVal,
				node.ActionLabelTimeKey: strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10),
				node.EventIDLabelKey:    testEventID,
			},
		},
		Spec: v1.NodeSpec{Unschedulable: true},
	})
	nthConfig := config.Config{NodeName: testNodeName}
	drainHelper := &drain.Helper{Ctx: context.TODO(), Client: client}
	tNode, err := node.NewWithValues(nthConfig, drainHelper, func() (int64, error) { return uptimeSeconds, nil })
	h.Ok(t, err)

	store := interruptioneventstore.New(nthConfig)
	h.Ok(t, handleRebootUncordon(testNodeName, store, *tNode))
	store.AddInterruptionEvent(&monitor.InterruptionEvent{
		EventID:   testEventID,
		Kind:      monitor.ScheduledEventKind,
		State:     "active",
		NodeName:  testNodeName,
		StartTime: time.Now(),
	})

	k8sNode, err := client.CoreV1().Nodes().Get(context.TODO(), testNodeName, metav1.GetOptions{})
	h.Ok(t, err)
	return store, k8sNode
}

func TestHandleRebootUncordonNotRebootedKeepsEvent(t *testing.T) {
	store, k8sNode := startOnLabeledNode(t, 86400)

	h.Equals(t, true, store.ShouldDrainNode())
	h.Equals(t, true, k8sNode.Spec.Unschedulable)
	h.Equals(t, testEventID, k8sNode.Labels[node.EventIDLabelKey])
}

func TestHandleRebootUncordonRebootedIgnoresEvent(t *testing.T) {
	store, k8sNode := startOnLabeledNode(t, 60)

	h.Equals(t, false, store.ShouldDrainNode())
	h.Equals(t, false, k8sNode.Spec.Unschedulable)
	_, labeled := k8sNode.Labels[node.EventIDLabelKey]
	h.Equals(t, false, labeled)
}
