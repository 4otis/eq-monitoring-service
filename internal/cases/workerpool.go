package cases

import (
	"context"
	"sync"

	"go.uber.org/zap"
)

type WorkerPool struct {
	debugName  string
	workerCnt  int
	wg         sync.WaitGroup
	inputCh    chan Task
	outputCh   chan Task
	scanSignal chan struct{}
	cancel     context.CancelFunc
	logger     *zap.Logger
}

type Task interface {
	Process(ctx context.Context) (Task, error)
}

func NewWorkerPool(debugName string,
	workerCnt int,
	inputCh chan Task,
	outputCh chan Task,
	logger *zap.Logger,
) *WorkerPool {
	return &WorkerPool{
		debugName:  debugName,
		workerCnt:  workerCnt,
		inputCh:    inputCh,
		outputCh:   outputCh,
		scanSignal: make(chan struct{}, workerCnt),
		logger:     logger,
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	p.logger.Debug("starting worker",
		zap.Int("workerCnt", p.workerCnt),
	)
	ctx, p.cancel = context.WithCancel(ctx)
	for i := 0; i < p.workerCnt; i++ {
		p.wg.Add(1)
		go p.worker(ctx, i)
	}
}

func (p *WorkerPool) Stop() {
	p.cancel()
	p.wg.Wait()
}

func (p *WorkerPool) worker(ctx context.Context, id int) {
	defer p.wg.Done()
	for {
		select {
		case task, ok := <-p.inputCh:
			if !ok {
				p.logger.Debug("ch closed, stopping worker", zap.Int("wID", id))
				return
			}

			func() {
				defer func() {
					if r := recover(); r != nil {
						p.logger.Error("worker panic recovered",
							zap.Int("wID", id),
							zap.Any("panic", r),
						)
					}
				}()

				p.logger.Debug("task",
					zap.String("wp", p.debugName),
					zap.Any("show task", task),
				)
				res, err := task.Process(ctx)
				if err != nil {
					p.logger.Error("failed to process", zap.Int("wID", id), zap.Error(err))
					return
				}

				select {
				case p.outputCh <- res:
				case <-ctx.Done():
					p.logger.Info("stopped by context while sending res", zap.Int("wID", id))
					return
				}
			}()
		case p.scanSignal <- struct{}{}:
		case <-ctx.Done():
			p.logger.Info("stopped by context", zap.Int("wID", id))
			return
		}
	}
}

func (p *WorkerPool) GetSignalCh() <-chan struct{} {
	return p.scanSignal
}
