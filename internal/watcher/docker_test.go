package watcher

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Opt in with a locally available Alpine image on a test Docker host.
func TestContainerEvents(t *testing.T) {
	image := os.Getenv("NOTIFY_TEST_ALPINE")
	if image == "" {
		t.Skip("set NOTIFY_TEST_ALPINE to run the Docker integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	w, err := NewDockerWatcher("start,die")
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan Event, 16)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, events) }()
	name := "notify-test-" + time.Now().Format("150405.000000")
	// Wait for the event subscription before starting the short-lived container.
	time.Sleep(time.Second)
	if b, err := exec.CommandContext(ctx, "docker", "run", "--pull=never", "--rm", "--name", name, image, "true").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	for _, want := range []string{"start", "completed"} {
		for {
			select {
			case err := <-done:
				t.Fatalf("watcher stopped: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case e := <-events:
				if e.Service != name {
					continue
				}
				if e.Action != want {
					t.Fatalf("got %q, want %q", e.Action, want)
				}
			}
			break
		}
	}
}
