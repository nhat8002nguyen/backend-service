package scheduler

import (
	"context"
	"fmt"
	"time"

	"backend-service/internal/worker"
	"backend-service/pkg/logger"

	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

type Scheduler struct {
	cron       *cron.Cron
	workerPool *worker.WorkerPool
	ctx        context.Context
	cancel     context.CancelFunc
}

type ScheduledJob struct {
	ID       string
	Schedule string
	Job      worker.Job
}

func NewScheduler(workerPool *worker.WorkerPool) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	c := cron.New(cron.WithLocation(time.UTC))

	return &Scheduler{
		cron:       c,
		workerPool: workerPool,
		ctx:        ctx,
		cancel:     cancel,
	}
}

func (s *Scheduler) Start() {
	logger.GetLogger().Info("Starting job scheduler")
	s.cron.Start()

	go s.run()
}

func (s *Scheduler) run() {
	<-s.ctx.Done()
	s.cron.Stop()
	logger.GetLogger().Info("Job scheduler stopped")
}

func (s *Scheduler) AddJob(schedule string, job worker.Job) (cron.EntryID, error) {
	entryID, err := s.cron.AddFunc(schedule, func() {
		logger.GetLogger().WithFields(logrus.Fields{
			"job_id":   job.GetID(),
			"schedule": schedule,
		}).Info("Scheduled job triggered")

		if err := s.workerPool.SubmitJob(job); err != nil {
			logger.GetLogger().WithFields(logrus.Fields{
				"job_id": job.GetID(),
				"error":  err.Error(),
			}).Error("Failed to submit scheduled job to worker pool")
		}
	})

	if err != nil {
		return 0, fmt.Errorf("failed to add scheduled job: %w", err)
	}

	logger.GetLogger().WithFields(logrus.Fields{
		"job_id":   job.GetID(),
		"schedule": schedule,
		"entry_id": entryID,
	}).Info("Scheduled job added")

	return entryID, nil
}

func (s *Scheduler) RemoveJob(entryID cron.EntryID) {
	s.cron.Remove(entryID)
	logger.GetLogger().WithField("entry_id", entryID).Info("Scheduled job removed")
}

func (s *Scheduler) GetEntries() []cron.Entry {
	return s.cron.Entries()
}

func (s *Scheduler) Stop() {
	logger.GetLogger().Info("Stopping job scheduler")
	s.cancel()
}

func (s *Scheduler) AddDailyCleanupJob() error {
	cleanupJob := &worker.DataProcessingJob{
		ID:   fmt.Sprintf("daily-cleanup-%d", time.Now().Unix()),
		Data: map[string]interface{}{"type": "cleanup"},
	}

	_, err := s.AddJob("0 2 * * *", cleanupJob)
	return err
}

func (s *Scheduler) AddHourlyReportJob() error {
	reportJob := &worker.EmailJob{
		ID:      fmt.Sprintf("hourly-report-%d", time.Now().Unix()),
		To:      "admin@example.com",
		Subject: "Hourly System Report",
		Body:    "This is an automated hourly report.",
	}

	_, err := s.AddJob("0 * * * *", reportJob)
	return err
}

func (s *Scheduler) AddWeeklyBackupJob() error {
	backupJob := &worker.DataProcessingJob{
		ID:   fmt.Sprintf("weekly-backup-%d", time.Now().Unix()),
		Data: map[string]interface{}{"type": "backup"},
	}

	_, err := s.AddJob("0 3 * * 0", backupJob)
	return err
}
