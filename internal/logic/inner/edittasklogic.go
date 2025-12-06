package inner

import (
	"context"
	"errors"
	"github.com/gorhill/cronexpr"
	"strings"
	"time"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/tools"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
)

type EditTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEditTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EditTaskLogic {
	return &EditTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EditTaskLogic) EditTask(req *types.EditTaskRequest) (resp *types.EditTaskResponse, err error) {
	resp = &types.EditTaskResponse{}

	if err := l.verify(req); err != nil {
		return resp, err
	}

	task, err := l.svcCtx.TaskModelW.FindOne(l.ctx, req.Id)
	if err != nil {
		return resp, err
	}

	curT := uint64(time.Now().Unix())
	if len(req.Name) > 0 {
		task.Name = req.Name
	}
	if len(req.Type) > 0 {
		task.Type = req.Type

		if req.Type == "cron" {
			task.CronExpr = req.Expr
			task.NextTriggerTime = uint64(req.TriggerTime)
		}

		if req.Type == "once" {
			if req.TriggerTime > 0 {
				task.TriggerTime = uint64(req.TriggerTime)
				task.NextTriggerTime = uint64(req.TriggerTime)
			}
		}
	}
	if req.Level > 0 {
		task.Level = uint64(req.Level)
	}
	if req.Priority > 0 {
		task.Priority = uint64(req.Priority)
	}
	if req.TriggerType > 0 {
		task.TriggerType = uint64(req.TriggerType)
	}
	if len(req.CallbackUrl) > 0 {
		task.CallbackUrl = req.CallbackUrl
	}
	if len(req.CallbackMethod) > 0 {
		task.CallbackMethod = req.CallbackMethod
	}

	task.UpdatedAt = curT

	if err := l.svcCtx.TaskModelW.Update(l.ctx, task); err != nil {
		return resp, err
	}

	return resp, nil
}

func (l *EditTaskLogic) verify(req *types.EditTaskRequest) error {
	if req.TriggerType == 0 {
		req.TriggerType = 1
	}
	if req.Level == 0 {
		req.Level = 1
	}
	if req.Priority == 0 {
		req.Priority = 1
	}
	if len(req.CallbackMethod) > 0 {
		req.CallbackMethod = strings.ToUpper(req.CallbackMethod)
	}

	if req.Type == "cron" && len(req.Expr) == 0 {
		return errors.New("cron expr invalid")
	}

	if req.Type == "cron" {
		if len(req.Expr) == 0 {
			return errors.New("cron expr invalid")
		}
		expression, err := cronexpr.Parse(req.Expr)
		if err != nil {
			return err
		}
		t1, err := tools.FormatToDestLocationFromTime(time.Now(), "Asia/Shanghai")
		if err != nil {
			return err
		}

		tTime := expression.Next(t1)

		req.TriggerTime = int(tTime.Unix())
	}

	return nil
}
