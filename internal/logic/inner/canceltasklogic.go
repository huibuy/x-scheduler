package inner

import (
	"context"
	"time"

	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
)

type CancelTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCancelTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelTaskLogic {
	return &CancelTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CancelTaskLogic) CancelTask(req *types.CancelTaskRequest) (resp *types.CancelTaskResponse, err error) {
	resp = &types.CancelTaskResponse{}

	task, err := l.svcCtx.TaskModelW.FindOne(l.ctx, uint64(req.TaskId))
	if err != nil {
		l.Errorw("TaskModelW.FindOne", logx.Field("err", err), logx.Field("req", req))
		return resp, err
	}

	task.Status = 3
	task.UpdatedAt = uint64(time.Now().Unix())

	if err := l.svcCtx.TaskModelW.Update(l.ctx, task); err != nil {
		l.Errorw("TaskModelW.Update", logx.Field("err", err), logx.Field("req", req))
		return resp, err
	}

	return resp, nil
}
