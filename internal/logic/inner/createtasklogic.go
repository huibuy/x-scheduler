package inner

import (
	"context"
	"errors"
	"github.com/gorhill/cronexpr"
	"strings"
	"time"
	"x-scheduler/internal/model"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/tools"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
)

type CreateTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskLogic {
	return &CreateTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTaskLogic) CreateTask(req *types.CreateTaskRequest) (resp *types.CreateTaskResponse, err error) {
	resp = &types.CreateTaskResponse{}

	if err := l.verify(req); err != nil {
		return resp, err
	}

	curT := uint64(time.Now().Unix())
	task := model.Task{
		Name:            req.Name,
		Type:            req.Type,
		CronExpr:        req.Expr,
		Level:           uint64(req.Level),
		Priority:        uint64(req.Priority),
		TriggerType:     uint64(req.TriggerType),
		TriggerTime:     uint64(req.TriggerTime),
		NextTriggerTime: uint64(req.TriggerTime),
		Status:          1,
		Msg:             req.Msg,
		TriggerNum:      0,
		CallbackMethod:  req.CallbackMethod,
		CallbackUrl:     req.CallbackUrl,
		UpdatedAt:       curT,
		CreatedAt:       curT,
		DeletedAt:       0,
	}

	insertRet, err := l.svcCtx.TaskModelW.Insert(l.ctx, &task)
	if err != nil {
		l.Errorw("TaskModelW.Insert", logx.Field("err", err))
		return resp, err
	}
	id, _ := insertRet.LastInsertId()
	resp.TaskId = int(id)

	return resp, nil
}

func (l *CreateTaskLogic) verify(req *types.CreateTaskRequest) error {
	if req.TriggerType == 0 {
		req.TriggerType = 1
	}
	if req.Level == 0 {
		req.Level = 1
	}
	if req.Priority == 0 {
		req.Priority = 1
	}
	if len(req.CallbackMethod) == 0 {
		req.CallbackMethod = "POST"
	} else {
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
