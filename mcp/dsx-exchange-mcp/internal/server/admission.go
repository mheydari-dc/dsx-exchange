// Copyright 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package server

import "golang.org/x/sync/semaphore"

type admissionLimiter struct {
	sem *semaphore.Weighted
}

func newAdmissionLimiter(limit int) *admissionLimiter {
	if limit <= 0 {
		// no limit, allow all tool-calls through
		return nil
	}
	return &admissionLimiter{sem: semaphore.NewWeighted(int64(limit))}
}

func (l *admissionLimiter) tryAcquire() bool {
	if l == nil {
		// no limit, allow all tool-calls through
		return true
	}
	return l.sem.TryAcquire(1)
}

func (l *admissionLimiter) release() {
	if l == nil {
		return
	}
	l.sem.Release(1)
}
