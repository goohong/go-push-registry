package main

import (
	"log"
	"sync"
)

type Sender interface {
	Send(token, message string) error
}

type LogSender struct{}

func (LogSender) Send(token, message string) error {
	log.Printf("send: token=%s msg=%s", token, message)
	return nil
}

type Job struct {
	Token   string
	Message string
}

type Worker struct {
	jobs   chan Job
	sender Sender
	wg     sync.WaitGroup
}

func NewWorker(sender Sender, queueSize int) *Worker {
	return &Worker{jobs: make(chan Job, queueSize), sender: sender}
}

func (w *Worker) Enqueue(job Job) {
	w.jobs <- job
}

func (w *Worker) Start(n int) {
	for i := 0; i < n; i++ {
		w.wg.Add(1)
		go func() {
			defer w.wg.Done()
			for job := range w.jobs {
				if err := w.sender.Send(job.Token, job.Message); err != nil {
					log.Printf("send 실패: token=%s err=%v", job.Token, err)
				}
			}
		}()
	}
}

// Stop은 더 이상 작업을 받지 않고, 큐에 남은 작업이 모두 발송될 때까지 기다린다.
func (w *Worker) Stop() {
	close(w.jobs)
	w.wg.Wait()
}
