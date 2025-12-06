package inner

import (
	"context"
	"time"

	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
)

type DeleteTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTaskLogic {
	return &DeleteTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTaskLogic) DeleteTask(req *types.DeleteTaskRequest) (resp *types.DeleteTaskResponse, err error) {
	resp = &types.DeleteTaskResponse{}

	task, err := l.svcCtx.TaskModelW.FindOne(l.ctx, uint64(req.TaskId))
	if err != nil {
		l.Errorw("TaskModelW.FindOne", logx.Field("err", err), logx.Field("req", req))
		return resp, err
	}

	task.DeletedAt = uint64(time.Now().Unix())

	if err := l.svcCtx.TaskModelW.Update(l.ctx, task); err != nil {
		l.Errorw("TaskModelW.Update", logx.Field("err", err), logx.Field("req", req))
		return resp, err
	}

	return resp, nil
}
