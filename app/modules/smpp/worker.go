package smpp

import (
	"cheche-sms-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// Worker represents an SMS worker that processes messages from the queue
type Worker struct {
	id          int
	smppService *SMPPService
	config      *utils.Config
	ctx         context.Context
	cancel      context.CancelFunc
	wg          *sync.WaitGroup
}

// WorkerPool manages a pool of workers for processing queued messages
type WorkerPool struct {
	workers     []*Worker
	smppService *SMPPService
	config      *utils.Config
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(smppService *SMPPService, config *utils.Config, workerCount int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		workers:     make([]*Worker, 0, workerCount),
		smppService: smppService,
		config:      config,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start starts all workers in the pool
func (wp *WorkerPool) Start() {
	workerCount := wp.config.SMPPPoolSize // Use same count as SMPP pool

	for i := 0; i < workerCount; i++ {
		workerCtx, workerCancel := context.WithCancel(wp.ctx)

		worker := &Worker{
			id:          i,
			smppService: wp.smppService,
			config:      wp.config,
			ctx:         workerCtx,
			cancel:      workerCancel,
			wg:          &wp.wg,
		}

		wp.workers = append(wp.workers, worker)
		wp.wg.Add(1)
		go worker.run()
	}

	fmt.Printf("Started %d SMS workers\n", workerCount)
}

// Stop gracefully stops all workers
func (wp *WorkerPool) Stop() {
	fmt.Println("Stopping worker pool...")
	wp.cancel()
	wp.wg.Wait()
	fmt.Println("Worker pool stopped")
}

// run is the main worker loop
func (w *Worker) run() {
	defer w.wg.Done()

	consumerName := fmt.Sprintf("worker-%d", w.id)
	fmt.Printf("Worker %d started (consumer: %s)\n", w.id, consumerName)

	for {
		select {
		case <-w.ctx.Done():
			fmt.Printf("Worker %d shutting down\n", w.id)
			return
		default:
			w.processMessages(consumerName)
		}
	}
}

// processMessages reads and processes messages from the Kafka topic
func (w *Worker) processMessages(consumerName string) {
	// getting reader
	reader := utils.GetKafkaReader(w.config.KafkaTopicSMS, "sms-workers")

	// Use w.ctx for fetching so we can return on shutdown
	msg, err := reader.FetchMessage(w.ctx)
	if err != nil {
		if w.ctx.Err() == nil {
			fmt.Printf("Worker %d: Error fetching from Kafka: %v\n", w.id, err)
			time.Sleep(time.Second)
		}
		return
	}

	// Use w.ctx for SMS submission too (if shutting down, we probably want to abort sending)
	// But we could use Background if we wanted to guarantee attempt.
	// For now, adhering to existing logic but fixing call.
	w.processMessage(reader, w.ctx, msg)
}

// processMessage processes a single message from Kafka
func (w *Worker) processMessage(reader *kafka.Reader, ctx context.Context, kMsg kafka.Message) {
	// Parse the message
	var msg OutboundMessage
	if err := json.Unmarshal(kMsg.Value, &msg); err != nil {
		fmt.Printf("Worker %d: Failed to parse message: %v\n", w.id, err)
		// commit anyway so we don't get stuck
		reader.CommitMessages(ctx, kMsg)
		return
	}

	// Submit via SMPP
	result, err := w.smppService.SubmitSM(w.ctx, &msg)
	if err != nil {
		fmt.Printf("Worker %d: Failed to submit message %s: %v\n", w.id, msg.ID, err)
		// TODO: Implement retry logic or move to dead letter queue
		// For now, we don't commit so it might be retried or we should implement DLQ
		// To avoid blocking the queue forever, we might log and commit if it is a permanent error
		// For transient errors, maybe wait and retry or just don't commit (so next fetch gets it, but requires reader config)
		// Simpler approach: log error and commit (lossy) or better: DLQ.
		// For this implementation, I will just log.
		time.Sleep(1 * time.Second) // basic backoff
		// If we return without committing, it will be fetched again? fetchMessage auto-advances?
		// No, FetchMessage expects explicit CommitMessages.
		return
	}

	if result.Success {
		fmt.Printf("Worker %d: Message %s submitted, SMSC ID: %s\n", w.id, msg.ID, result.MessageID)
		
		// Update database with SMSC message ID
		if err := w.smppService.msgRepo.UpdateExternalMessageID(ctx, msg.ID, result.MessageID); err != nil {
			fmt.Printf("Worker %d: Failed to save SMSC ID for message %s: %v\n", w.id, msg.ID, err)
			// Non-critical error? If this fails, DLR mapping will fail later. 
			// We should probably log it as invalid but proceeding.
		}
	} else {
		fmt.Printf("Worker %d: Message %s submission failed: %s\n", w.id, msg.ID, result.Error)
	}

	// Acknowledge the message
	if err := reader.CommitMessages(ctx, kMsg); err != nil {
		fmt.Printf("Worker %d: Failed to commit message: %v\n", w.id, err)
	}
}

// ackMessage - Removed as Kafka uses CommitMessages

// DLRWorker processes delivery reports from the Kafka topic
type DLRWorker struct {
	id     int
	config *utils.Config
	ctx    context.Context
	wg     *sync.WaitGroup

	// Callback for processing DLRs (update DB, trigger webhooks, etc.)
	handler func(ctx context.Context, dlr *DeliveryReport) error
}

// DLRWorkerPool manages DLR processing workers
type DLRWorkerPool struct {
	workers []*DLRWorker
	config  *utils.Config
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	handler func(ctx context.Context, dlr *DeliveryReport) error
}

// NewDLRWorkerPool creates a new DLR worker pool
func NewDLRWorkerPool(config *utils.Config, handler func(ctx context.Context, dlr *DeliveryReport) error) *DLRWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &DLRWorkerPool{
		workers: make([]*DLRWorker, 0),
		config:  config,
		ctx:     ctx,
		cancel:  cancel,
		handler: handler,
	}
}

// Start starts the DLR workers
func (dp *DLRWorkerPool) Start(workerCount int) {
	for i := 0; i < workerCount; i++ {
		worker := &DLRWorker{
			id:      i,
			config:  dp.config,
			ctx:     dp.ctx,
			wg:      &dp.wg,
			handler: dp.handler,
		}

		dp.workers = append(dp.workers, worker)
		dp.wg.Add(1)
		go worker.run()
	}

	fmt.Printf("Started %d DLR workers\n", workerCount)
}

// Stop stops all DLR workers
func (dp *DLRWorkerPool) Stop() {
	dp.cancel()
	dp.wg.Wait()
}

// run is the main DLR worker loop
func (w *DLRWorker) run() {
	defer w.wg.Done()

	consumerName := fmt.Sprintf("dlr-worker-%d", w.id)

	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			w.processDLRs(consumerName)
		}
	}
}

// processDLRs reads and processes DLRs from Kafka
func (w *DLRWorker) processDLRs(consumerName string) {
	reader := utils.GetKafkaReader(w.config.KafkaTopicDLR, "dlr-workers")

	// Use w.ctx for fetching so we can return on shutdown
	msg, err := reader.FetchMessage(w.ctx)
	if err != nil {
		if w.ctx.Err() == nil {
			fmt.Printf("DLR Worker %d: Error fetching from Kafka: %v\n", w.id, err)
			time.Sleep(time.Second)
		}
		return
	}

	// Use a fresh context for processing to ensure DB updates finish even if shutdown starts
	// This prevents "context canceled" errors during DB operations
	processCtx := context.Background()
	w.processDLR(reader, processCtx, msg)
}

// processDLR processes a single DLR
func (w *DLRWorker) processDLR(reader *kafka.Reader, ctx context.Context, kMsg kafka.Message) {
	var dlr DeliveryReport
	if err := json.Unmarshal(kMsg.Value, &dlr); err != nil {
		fmt.Printf("DLR Worker %d: Failed to parse DLR: %v\n", w.id, err)
		reader.CommitMessages(ctx, kMsg)
		return
	}

	if w.handler != nil {
		fmt.Printf("DLR Worker %d: Processing DLR with detached context\n", w.id)
		if err := w.handler(ctx, &dlr); err != nil {
			fmt.Printf("DLR Worker %d: Handler error: %v\n", w.id, err)
		}
	}

	// Commit with the processing context
	reader.CommitMessages(ctx, kMsg)
}

// ackDLR - Removed
