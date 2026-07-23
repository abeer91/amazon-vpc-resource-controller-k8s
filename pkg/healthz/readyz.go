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
	"fmt"
	"net/http"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
)

// InformerProvider returns a controller-runtime informer for readiness checks.
type InformerProvider func(ctx context.Context) (cache.Informer, error)

// CacheSyncedChecker returns a readiness checker that succeeds only after the
// provided informer's watch cache has synced.
func CacheSyncedChecker(name string, getInformer InformerProvider, log logr.Logger) healthz.Checker {
	log.Info(fmt.Sprintf("%s readyz check was added", name))
	return func(req *http.Request) error {
		ctx := context.Background()
		if req != nil && req.Context() != nil {
			ctx = req.Context()
		}

		informer, err := getInformer(ctx)
		if err != nil {
			log.Error(err, "readyz check failed to get informer", "name", name)
			return fmt.Errorf("%s informer unavailable: %w", name, err)
		}
		if !informer.HasSynced() {
			err := fmt.Errorf("%s watch cache not synced", name)
			log.V(1).Info("readyz check failed", "name", name, "error", err.Error())
			return err
		}
		log.V(1).Info("readyz check passed", "name", name)
		return nil
	}
}

// ObjectInformerProvider returns an InformerProvider that fetches/creates the
// informer for obj from the given cache.
func ObjectInformerProvider(c cache.Cache, obj client.Object) InformerProvider {
	return func(ctx context.Context) (cache.Informer, error) {
		return c.GetInformer(ctx, obj)
	}
}
