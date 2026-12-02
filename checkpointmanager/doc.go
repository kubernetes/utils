/*
Copyright 2026 The Kubernetes Authors.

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

// Package checkpointmanager stores checkpoints as files in a directory. It is
// the checkpoint manager of the kubelet, with the same API and the same files,
// for code which cannot import k8s.io/kubernetes.
//
// Think twice before adding a new checkpoint:
//   - A checksum of a Go value covers its type names. It no longer matches
//     once a type is changed, renamed or moved. Pass the stored bytes or
//     string to checksum.New instead.
//   - Reading a checkpoint which an older version wrote is up to the caller.
package checkpointmanager
