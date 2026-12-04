// Copyright © 2026 Dell Inc. or its subsidiaries. All Rights Reserved.
//
// This software contains the intellectual property of Dell Inc.
// or is licensed to Dell Inc. from third parties. Use of this software
// and the intellectual property contained therein is expressly limited to the
// terms and conditions of the License Agreement under which it is provided by or
// on behalf of Dell Inc. or its subsidiaries.

package main

import (
	"context"
	"os"
	"syscall"
	"testing"
)

func TestHandleSignalCancelsAndExits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signals := make(chan os.Signal, 1)
	exitCalled := make(chan struct{})

	done := make(chan struct{})
	go func() {
		handleSignal(ctx, signals, cancel, func() {
			close(exitCalled)
		})
		close(done)
	}()

	signals <- syscall.SIGTERM

	select {
	case <-exitCalled:
	case <-done:
		t.Fatal("signal handler returned without invoking exit")
	}

	if err := ctx.Err(); err != context.Canceled {
		t.Fatalf("signal handler context error = %v, want %v", err, context.Canceled)
	}

	<-done
}
