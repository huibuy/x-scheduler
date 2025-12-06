package scheduler

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"x-scheduler/internal/model"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
	"github.com/bestsolana/go-kit/core/threading"
)

type IScheduler interface {
	Run()
}

type Scheduler struct {
	svc      *svc.ServiceContext
	ctx      context.Context
	workPool int
	workMsg  chan model.Task
	sig      chan os.Signal
	cancel   context.CancelFunc
}

func NewScheduler(ctx context.Context, svc *svc.ServiceContext) IScheduler {
	ctx, cancel := context.WithCancel(ctx)

	return &Scheduler{
		ctx:      ctx,
		svc:      svc,
		workPool: 100,
		workMsg:  make(chan model.Task, 1),
		sig:      make(chan os.Signal, 1),
		cancel:   cancel,
	}
}

func (s *Scheduler) Run() {
	if err := recover(); err != nil {
		logx.WithContext(context.Background()).Errorw("scheduler-run", logx.Field("err", err))
		s.Run()
	}

	// 注册系统信号
	s.regSig()

	t := time.NewTicker(time.Second * 10)
	s.schedule()

	for {
		select {
		case <-t.C:
			threading.GoSafe(func() {
				if s.isExistsSchedRunning() {
					logx.Infow("schedule-have-running...")
					return
				}

				if err := s.schedRunning(); err != nil {
					logx.Infow("schedule-run-failed...")
					return
				}

				defer s.schedFinish()

				var page uint64 = 1
				var pageSize uint64 = 100
				for {
					ctx := context.Background()
					offset, limit := model.PageConvertOffsetLimit(page, pageSize)
					page++

					list, err := s.svc.TaskModelW.FindAllOnTimeByPage(ctx, offset, limit)
					if err != nil && err != model.ErrNotFound {
						logx.WithContext(ctx).Errorw("TaskModelR.FindAllOnTimeByPage", logx.Field("err", err))
						continue
					}
					if err == model.ErrNotFound || list == nil {
						break
					}

					for _, v := range list {

						logx.Infow("schedule-iter", logx.Field("task", v), logx.Field("now", time.Now().Unix()))

						s.workMsg <- *v
					}
				}
			})
		case <-s.ctx.Done():
			logx.Infow("schedule-iter-stop")
			return

		case sig := <-s.sig:
			logx.Infow("signal-trigger", logx.Field("sig", sig))
			s.cancel()
		}
	}
}

func (s *Scheduler) schedule() {
	for i := 0; i < s.workPool; i++ {
		go s.worker(i)
	}
}

func (s *Scheduler) worker(id int) {
	if err := recover(); err != nil {
		logx.Errorw("scheduler-worker-panic", logx.Field("err", err))
		go s.worker(id)
	}

	logx.Infof("[%d]worker-start...", id)

	aliveT := time.NewTicker(time.Second * 30)

	for {
		select {
		case msg := <-s.workMsg:

			logx.Infow("task-msg", logx.Field("msg", msg))

			s.dispatch(msg, id)

		case <-s.ctx.Done():
			logx.Infof("schedule-work-stop, worker id(%d)", id)
			return

		case <-aliveT.C:
			logx.Infof("schedule-work-alive, worker id(%d)", id)
		}
	}
}

func (s *Scheduler) dispatch(msg model.Task, id int) {
	if err := recover(); err != nil {
		logx.Errorw("scheduler-goroutine-panic", logx.Field("err", err))
	}
	cCtx := context.Background()
	if err := recover(); err != nil {
		logx.Errorw("goroutine panic", logx.Field("err", err))
	}

	if msg.Type == "once" {
		onceDis, err := NewTasker(cCtx, s.svc, &msg, id)
		if err != nil {
			logx.Errorw("build-tasker-failed", logx.Field("err", err))
			return
		}

		if err := onceDis.Dispatch(); err != nil {
			logx.Errorw("dispatch-failed", logx.Field("err", err))
		}
	}

	if msg.Type == "cron" {
		cronDis, err := NewCroner(cCtx, s.svc, &msg, id)
		if err != nil {
			logx.Errorw("build-tasker-failed", logx.Field("err", err))
			return
		}

		if err := cronDis.Dispatch(); err != nil {
			logx.Errorw("dispatch failed", logx.Field("err", err))
		}
	}
}

func (s *Scheduler) isExistsSchedRunning() bool {
	ret, err := s.svc.Redis.Get(types.LockIsExistsSchedRunning)
	if err != nil {
		return true
	}

	if ret == "1" {
		return true
	}
	return false
}

func (s *Scheduler) schedRunning() error {
	if err := s.svc.Redis.Setex(types.LockIsExistsSchedRunning, "1", 60*30); err != nil {
		logx.Errorw("set-sched-running-failed", logx.Field("err", err))
		return err
	}

	return nil
}

func (s *Scheduler) schedFinish() {
	s.svc.Redis.Del(types.LockIsExistsSchedRunning)
}

func (s *Scheduler) regSig() {
	// reg signal
	signal.Notify(s.sig, syscall.SIGTERM, syscall.SIGKILL)
}
