package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"backend-service/internal/config"
	"backend-service/internal/queue"
	"backend-service/pkg/logger"

	"github.com/sirupsen/logrus"
)

type Job interface {
	Execute(ctx context.Context) error
	GetID() string
	GetType() string
}

type WorkerPool struct {
	workers    int
	jobQueue   chan Job
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	kafkaQueue *queue.KafkaManager
}

type EmailJob struct {
	ID      string
	To      string
	Subject string
	Body    string
}

func (j *EmailJob) Execute(ctx context.Context) error {
	logger.GetLogger().WithFields(logrus.Fields{
		"job_id": j.ID,
		"type":   j.GetType(),
		"to":     j.To,
	}).Info("Executing email job")

	time.Sleep(2 * time.Second)

	logger.GetLogger().WithFields(logrus.Fields{
		"job_id": j.ID,
	}).Info("Email job completed")

	return nil
}

func (j *EmailJob) GetID() string {
	return j.ID
}

func (j *EmailJob) GetType() string {
	return "email"
}

type DataProcessingJob struct {
	ID   string
	Data map[string]interface{}
}

func (j *DataProcessingJob) Execute(ctx context.Context) error {
	logger.GetLogger().WithFields(logrus.Fields{
		"job_id": j.ID,
		"type":   j.GetType(),
	}).Info("Executing data processing job")

	time.Sleep(5 * time.Second)

	logger.GetLogger().WithFields(logrus.Fields{
		"job_id": j.ID,
	}).Info("Data processing job completed")

	return nil
}

func (j *DataProcessingJob) GetID() string {
	return j.ID
}

func (j *DataProcessingJob) GetType() string {
	return "data_processing"
}

func NewWorkerPool(cfg *config.WorkerConfig, kafkaQueue *queue.KafkaManager) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		workers:    cfg.MaxWorkers,
		jobQueue:   make(chan Job, cfg.QueueSize),
		ctx:        ctx,
		cancel:     cancel,
		kafkaQueue: kafkaQueue,
	}
}

func (wp *WorkerPool) Start() {
	logger.GetLogger().WithField("workers", wp.workers).Info("Starting worker pool")

	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	logger.GetLogger().WithField("worker_id", id).Info("Worker started")

	for {
		select {
		case job := <-wp.jobQueue:
		logger.GetLogger().WithFields(logrus.Fields{
			"worker_id": id,
			"job_id":    job.GetID(),
			"job_type":  job.GetType(),
		}).Info("Worker processing job")

			if err := job.Execute(wp.ctx); err != nil {
				logger.GetLogger().WithFields(logrus.Fields{
					"worker_id": id,
					"job_id":    job.GetID(),
					"error":     err.Error(),
				}).Error("Job execution failed")
			}

		case <-wp.ctx.Done():
			logger.GetLogger().WithField("worker_id", id).Info("Worker stopped")
			return
		}
	}
}

func (wp *WorkerPool) SubmitJob(job Job) error {
	select {
	case wp.jobQueue <- job:
		logger.GetLogger().WithFields(logrus.Fields{
			"job_id":   job.GetID(),
			"job_type": job.GetType(),
		}).Info("Job submitted to worker pool")
		return nil
	default:
		return fmt.Errorf("job queue is full")
	}
}

func (wp *WorkerPool) Stop() {
	logger.GetLogger().Info("Stopping worker pool")
	wp.cancel()
	wp.wg.Wait()
	close(wp.jobQueue)
}

func (wp *WorkerPool) GetQueueSize() int {
	return len(wp.jobQueue)
}

func (wp *WorkerPool) GetQueueCapacity() int {
	return cap(wp.jobQueue)
}
