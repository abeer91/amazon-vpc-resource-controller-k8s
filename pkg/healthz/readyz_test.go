// Copyright Amazon.com Inc. or its affiliates. All Rights Reserved.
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

package healthz

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	toolscache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

type fakeInformer struct {
	synced bool
}

func (f *fakeInformer) AddEventHandler(toolscache.ResourceEventHandler) (toolscache.ResourceEventHandlerRegistration, error) {
	return nil, nil
}

func (f *fakeInformer) AddEventHandlerWithResyncPeriod(toolscache.ResourceEventHandler, time.Duration) (toolscache.ResourceEventHandlerRegistration, error) {
	return nil, nil
}

func (f *fakeInformer) RemoveEventHandler(toolscache.ResourceEventHandlerRegistration) error {
	return nil
}

func (f *fakeInformer) AddIndexers(toolscache.Indexers) error { return nil }

func (f *fakeInformer) HasSynced() bool { return f.synced }

func (f *fakeInformer) IsStopped() bool { return false }

var _ cache.Informer = &fakeInformer{}

func TestCacheSyncedChecker_Synced(t *testing.T) {
	checker := CacheSyncedChecker("SecurityGroupPolicy", func(context.Context) (cache.Informer, error) {
		return &fakeInformer{synced: true}, nil
	}, zap.New())

	assert.NoError(t, checker(&http.Request{}))
}

func TestCacheSyncedChecker_NotSynced(t *testing.T) {
	checker := CacheSyncedChecker("SecurityGroupPolicy", func(context.Context) (cache.Informer, error) {
		return &fakeInformer{synced: false}, nil
	}, zap.New())

	err := checker(&http.Request{})
	assert.Error(t, err)
	assert.EqualError(t, err, "SecurityGroupPolicy watch cache not synced")
}

func TestCacheSyncedChecker_InformerError(t *testing.T) {
	checker := CacheSyncedChecker("SecurityGroupPolicy", func(context.Context) (cache.Informer, error) {
		return nil, errors.New("boom")
	}, zap.New())

	err := checker(&http.Request{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SecurityGroupPolicy informer unavailable")
}

func TestAddReadyzChecker(t *testing.T) {
	handler := NewHealthzHandler(testTimeout)
	handler.AddReadyzChecker("ready-sgp-cache", CacheSyncedChecker("SecurityGroupPolicy", func(context.Context) (cache.Informer, error) {
		return &fakeInformer{synced: true}, nil
	}, zap.New()))
	assert.Len(t, handler.ReadyzCheckersMap, 1)
	_, ok := handler.ReadyzCheckersMap["ready-sgp-cache"]
	assert.True(t, ok)
}
