package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
)

type Handler func(context.Context, jobsdomain.Task) (jobsports.Completion, error)

type Engine struct {
	Store    *Store
	handler  Handler
	ctx      context.Context
	stop     context.CancelFunc
	wake     chan struct{}
	done     chan struct{}
	mutex    sync.Mutex
	lane     string
	active   map[string]context.CancelFunc
	siblings []*Engine
	running  sync.WaitGroup
	settled  func()
	OnError  func(error)
}

func Start(ctx context.Context, store *Store, handler Handler, onError func(error)) (*Engine, error) {
	if err := store.Recover(ctx); err != nil {
		return nil, err
	}
	main, err := startLane(ctx, store, jobsdomain.LaneMain, 1, handler, onError)
	if err != nil {
		return nil, err
	}
	lanes := []*Engine{main}
	for _, lane := range []string{jobsdomain.LaneMedia, jobsdomain.LaneMetadata, jobsdomain.LaneSidecar, jobsdomain.LaneLifecycle, jobsdomain.LaneAudit} {
		engine, err := startLane(ctx, store, lane, 1, handler, onError)
		if err != nil {
			for _, running := range lanes {
				running.stop()
			}
			for _, running := range lanes {
				<-running.done
			}
			return nil, err
		}
		lanes = append(lanes, engine)
	}
	for _, member := range lanes {
		for _, other := range lanes {
			if other != member {
				member.siblings = append(member.siblings, other)
			}
		}
	}
	return main, nil
}

func StartAnalysis(ctx context.Context, store *Store, handler Handler, onError func(error)) (*Engine, error) {
	if err := store.Recover(ctx); err != nil {
		return nil, err
	}
	return startLane(ctx, store, jobsdomain.LaneAnalysis, 1, handler, onError)
}

func StartDownload(ctx context.Context, store *Store, handler Handler, onError func(error), workers int) (*Engine, error) {
	if workers < 1 {
		workers = 1
	}
	return startLane(ctx, store, jobsdomain.LaneDownload, workers, handler, onError)
}

func startLane(ctx context.Context, store *Store, lane string, workers int, handler Handler, onError func(error)) (*Engine, error) {
	workerCtx, cancel := context.WithCancel(ctx)
	engine := &Engine{
		Store: store, handler: handler, ctx: workerCtx, stop: cancel,
		wake: make(chan struct{}, 1), done: make(chan struct{}), OnError: onError,
		lane: lane, active: make(map[string]context.CancelFunc),
	}
	engine.running.Add(workers)
	for index := 0; index < workers; index++ {
		go engine.loop()
	}
	go func() {
		engine.running.Wait()
		close(engine.done)
	}()
	return engine, nil
}

func (engine *Engine) Wake() {
	for _, member := range engine.group() {
		select {
		case member.wake <- struct{}{}:
		default:
		}
	}
}

func (engine *Engine) group() []*Engine {
	if len(engine.siblings) == 0 {
		return []*Engine{engine}
	}
	return append([]*Engine{engine}, engine.siblings...)
}

func (engine *Engine) Close() {
	group := engine.group()
	for _, member := range group {
		member.stop()
	}
	for _, member := range group {
		<-member.done
	}
}

// ObserveCompletion 只发送轻量唤醒；状态仍以持久化查询为准。
func (engine *Engine) ObserveCompletion(wake func()) {
	for _, member := range engine.group() {
		member.mutex.Lock()
		member.settled = wake
		member.mutex.Unlock()
	}
}
func (engine *Engine) notifySettled() {
	engine.mutex.Lock()
	wake := engine.settled
	engine.mutex.Unlock()
	if wake != nil {
		wake()
	}
}

func (engine *Engine) Create(ctx context.Context, source, title, key string) (jobsdomain.Task, error) {
	if engine.ctx.Err() != nil {
		return jobsdomain.Task{}, jobsdomain.ErrStopped
	}
	task, err := engine.Store.Create(ctx, source, title, key)
	if err == nil {
		engine.Wake()
	}
	return task, err
}

func (engine *Engine) CreateArchive(ctx context.Context, source, title, key string) (jobsdomain.Task, error) {
	if engine.ctx.Err() != nil {
		return jobsdomain.Task{}, jobsdomain.ErrStopped
	}
	task, err := engine.Store.CreateArchive(ctx, source, title, key)
	if err == nil {
		engine.Wake()
	}
	return task, err
}

func (engine *Engine) Cancel(ctx context.Context, id string) error {
	err := engine.Store.Cancel(ctx, id)
	if err != nil {
		return err
	}
	for _, member := range engine.group() {
		member.mutex.Lock()
		cancel := member.active[id]
		member.mutex.Unlock()
		if cancel != nil {
			cancel()
		}
	}
	engine.notifySettled()
	return nil
}

func (engine *Engine) loop() {
	defer engine.running.Done()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for engine.ctx.Err() == nil {
		task, err := engine.Store.claim(engine.ctx, engine.lane)
		if err == nil {
			engine.execute(task)
			continue
		}
		if !errors.Is(err, jobsdomain.ErrNotFound) && engine.ctx.Err() == nil && engine.OnError != nil {
			engine.OnError(errors.New("读取任务队列失败"))
		}
		select {
		case <-engine.ctx.Done():
			return
		case <-engine.wake:
		case <-ticker.C:
		}
	}
}

func (engine *Engine) execute(task jobsdomain.Task) {
	defer engine.notifySettled()
	ctx, cancel := context.WithCancel(engine.ctx)
	engine.mutex.Lock()
	if engine.active == nil {
		engine.active = make(map[string]context.CancelFunc)
	}
	engine.active[task.ID] = cancel
	engine.mutex.Unlock()

	// 取消可能在领取之后、注册 activeCancel 之前到达，以持久状态补足这个窗口。
	current, err := engine.Store.Inspect(ctx, task.ID)
	if err == nil && current.Status == "cancelling" {
		cancel()
	}
	var completion jobsports.Completion
	if err == nil {
		completion, err = invoke(ctx, task, engine.handler)
	}
	if err == nil {
		err = engine.Store.Complete(ctx, task.ID, completion)
		if err != nil && jobsdomain.CodeOf(err) == jobsdomain.FailureUnknown {
			err = jobsdomain.NewFailure(jobsdomain.FailureCommit, err)
		}
	}
	// 先读取任务上下文状态，再取消；否则单次请求超时会一律被当作中断。
	taskContextErr := ctx.Err()
	cancel()
	engine.mutex.Lock()
	delete(engine.active, task.ID)
	engine.mutex.Unlock()
	if err == nil {
		return
	}
	code := jobsdomain.CodeOf(err)
	failure := err
	code = executionFailureCode(code, taskContextErr)
	cleanup, release := context.WithTimeout(context.Background(), 5*time.Second)
	defer release()
	var terminal jobsdomain.Task
	if engine.ctx.Err() != nil {
		err = engine.Store.repository.Requeue(cleanup, task.ID)
	} else {
		terminal, err = engine.Store.finish(cleanup, task.ID, "failed", code, completion.PersistFailure)
	}
	if err != nil && engine.OnError != nil {
		engine.OnError(fmt.Errorf("任务 %s 状态保存失败", task.ID))
	} else if engine.OnError != nil && engine.ctx.Err() == nil {
		if terminal.Status == "failed" && terminal.ErrorCode != nil {
			engine.OnError(fmt.Errorf("任务 %s 第 %d 次执行失败（%s）: %w", task.ID, terminal.Attempt, *terminal.ErrorCode, jobsdomain.NewFailure(*terminal.ErrorCode, failure)))
		}
	}
}

// executionFailureCode 仅在任务上下文已结束时判定中断；单次请求超时不等于任务中断。
func executionFailureCode(code string, contextErr error) string {
	if code == jobsdomain.FailureUnknown && contextErr != nil {
		return jobsdomain.FailureInterrupted
	}
	return code
}

func invoke(ctx context.Context, task jobsdomain.Task, handler Handler) (completion jobsports.Completion, err error) {
	defer func() {
		if value := recover(); value != nil {
			err = jobsdomain.NewFailure(jobsdomain.FailureInternal, nil)
		}
	}()
	completion, err = handler(ctx, task)
	if err == nil && completion.Persist == nil {
		return completion, jobsdomain.NewFailure(jobsdomain.FailureInternal, nil)
	}
	return completion, err
}
