package main

import (
	"fmt"
	"sync"
	"testing"
)

// CountingSender는 발송 횟수만 세는 테스트 대역.
// 워커 여러 개가 동시에 호출하므로 카운터도 Mutex로 보호한다.
type CountingSender struct {
	mu    sync.Mutex
	count int
}

func (c *CountingSender) Send(token, message string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	return nil
}

func TestWorkerSendsAllJobs(t *testing.T) {
	sender := &CountingSender{}
	worker := NewWorker(sender, 100)
	worker.Start(3)

	for i := 0; i < 50; i++ {
		worker.Enqueue(Job{
			Token:   fmt.Sprintf("token-%d", i),
			Message: "약 드실 시간이에요",
		})
	}

	worker.Stop()

	if sender.count != 50 {
		t.Errorf("발송 수 불일치: got %d, want 50", sender.count)
	}
}
