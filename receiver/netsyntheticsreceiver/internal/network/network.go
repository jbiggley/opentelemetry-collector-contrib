package network

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

const resultsChanBuffer = 256

// Tester orchestrates a set of network probes, dispatching each by protocol
// to the appropriate Prober. Probes are managed individually via per-test
// context cancellation, enabling dynamic add/remove without a full restart.
type Tester struct {
	probers map[string]Prober
	tests   map[string]*types.NetworkTest
	cancels map[string]context.CancelFunc
	results chan types.TestResult
	rootCtx context.Context
	mu      sync.Mutex
	log     *zap.Logger
}

// NewTester creates a Tester. initialTests are added before Start is called.
// Key each test with NetworkTest.Key before passing; see factory.go for the
// "manual://<name>" convention.
func NewTester(probers map[string]Prober, initialTests []*types.NetworkTest, log *zap.Logger) *Tester {
	t := &Tester{
		probers: probers,
		tests:   make(map[string]*types.NetworkTest),
		cancels: make(map[string]context.CancelFunc),
		results: make(chan types.TestResult, resultsChanBuffer),
		log:     log,
	}
	for _, test := range initialTests {
		t.tests[test.Key] = test
	}
	return t
}

// Results returns the read-only channel of probe results.
func (nt *Tester) Results() <-chan types.TestResult {
	return nt.results
}

// Start begins running all enabled initial tests. ctx is used as the root
// context; cancelling it stops all probe goroutines.
func (nt *Tester) Start(ctx context.Context) {
	nt.rootCtx = ctx
	for _, test := range nt.tests {
		if test.Enabled {
			nt.startTestLocked(test)
		}
	}
}

// Stop is a no-op; cancel the context passed to Start to stop all probes.
func (nt *Tester) Stop() {}

// UpdateProbes adds new probe goroutines and cancels removed ones.
// Safe to call concurrently with running probes.
func (nt *Tester) UpdateProbes(added, removed []*types.NetworkTest) {
	nt.mu.Lock()
	defer nt.mu.Unlock()

	for _, test := range removed {
		if cancel, ok := nt.cancels[test.Key]; ok {
			cancel()
			delete(nt.cancels, test.Key)
			delete(nt.tests, test.Key)
		}
	}
	for _, test := range added {
		nt.tests[test.Key] = test
		if nt.rootCtx != nil && test.Enabled {
			nt.startTestLocked(test)
		}
	}
}

// startTestLocked starts a goroutine for test. Must be called with mu held
// (or during Start before concurrent access begins).
func (nt *Tester) startTestLocked(test *types.NetworkTest) {
	testCtx, cancel := context.WithCancel(nt.rootCtx)
	nt.cancels[test.Key] = cancel
	go nt.runTestLoop(testCtx, test)
}

func (nt *Tester) runTestLoop(ctx context.Context, test *types.NetworkTest) {
	interval := test.Interval
	if interval == 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			nt.runTest(ctx, test)
		}
	}
}

func (nt *Tester) runTest(ctx context.Context, test *types.NetworkTest) {
	prober, ok := nt.probers[test.Protocol]
	if !ok {
		nt.sendResult(types.TestResult{
			Host:      test.Host,
			Port:      test.Port,
			Protocol:  test.Protocol,
			Timestamp: time.Now().Unix(),
			Reachable: false,
			Error:     fmt.Sprintf("unsupported protocol: %s", test.Protocol),
		})
		return
	}
	nt.sendResult(prober.Probe(ctx, test))
}

func (nt *Tester) sendResult(result types.TestResult) {
	select {
	case nt.results <- result:
	default:
		nt.log.Debug("dropping probe result: results channel full",
			zap.String("host", result.Host),
			zap.String("protocol", result.Protocol))
	}
}
