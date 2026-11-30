package winsys

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestDispatchCoreTargetsUnder100Milliseconds(t *testing.T) {
	var completed atomic.Int32
	tasks := make([]applyTask, 4)
	for index := range tasks {
		tasks[index].run = func() ([]string, error) {
			time.Sleep(30 * time.Millisecond)
			completed.Add(1)
			return []string{fmt.Sprint(index)}, nil
		}
	}

	start := time.Now()
	result := dispatchApplyTasks(tasks)
	elapsed := time.Since(start)
	t.Logf("four independent 30ms targets completed in %.2f ms", float64(elapsed)/float64(time.Millisecond))
	if elapsed >= 100*time.Millisecond {
		t.Fatalf("core dispatch took %v, want under 100ms", elapsed)
	}
	if completed.Load() != 4 || !reflect.DeepEqual(result.Applied, []string{"0", "1", "2", "3"}) {
		t.Fatalf("incomplete or unordered target results: %+v", result)
	}
}
