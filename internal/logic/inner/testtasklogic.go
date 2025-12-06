package inner

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bestsolana/go-kit/rest/httpc"
	"time"
	"x-scheduler/internal/model"

	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
)

type TestTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTestTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestTaskLogic {
	return &TestTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestTaskLogic) TestTask(req *types.TestTaskRequest) (resp *types.TestTaskResponse, err error) {
	resp = &types.TestTaskResponse{}

	task, err := l.svcCtx.TaskModelW.FindOne(l.ctx, uint64(req.TaskId))
	if err != nil {
		return resp, err
	}

	callbackReq := types.CallbackReq{
		TaskId:          int(task.Id),
		TaskName:        task.Name,
		TaskType:        task.Type,
		Msg:             task.Msg,
		NextTriggerTime: task.NextTriggerTime,
	}
	reply := types.CallbackReply{}

	app, err := httpc.NewApp(task.Name, task.CallbackUrl)
	if err != nil {
		return resp, err
	}

	_, reqErr := app.Client().WithData(callbackReq).PostCtx(l.ctx, "", &reply)

	replyData := ""
	replyCode := 0
	replyMsg := ""
	if reqErr != nil {
		replyMsg = reqErr.Error()
		replyCode = 400
	} else {
		dataStr, err := json.Marshal(reply.Data)
		if err == nil && len(dataStr) > 0 {
			replyData = string(dataStr)
		}
		replyCode = reply.Code
		replyMsg = reply.Msg
	}

	curT := uint64(time.Now().Unix())

	sLog := model.SchedulerLog{
		TaskId:     task.Id,
		TriggerNum: task.TriggerNum + 1,
		ReplyCode:  uint64(replyCode),
		ReplyMsg:   fmt.Sprintf("trigger-custome:%s", replyMsg),
		ReplyData:  replyData,
		UpdatedAt:  curT,
		CreatedAt:  curT,
		DeletedAt:  0,
	}

	if _, err := l.svcCtx.SchedulerLogModelW.Insert(l.ctx, &sLog); err != nil {
		return resp, err
	}
	return resp, nil
}
