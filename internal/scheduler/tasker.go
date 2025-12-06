package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"x-scheduler/internal/model"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"

	"github.com/bestsolana/go-kit/core/logx"
	"github.com/bestsolana/go-kit/core/stores/redis"
	"github.com/bestsolana/go-kit/rest/httpc"
)

type Tasker interface {
	Dispatch() error
}

type tasker struct {
	logx.Logger
	redis.LockerResource

	t      *model.Task
	ctx    context.Context
	svc    *svc.ServiceContext
	workId int
}

func NewTasker(ctx context.Context, svc *svc.ServiceContext, t *model.Task, workId int) (Tasker, error) {
	logger := logx.WithContext(ctx)
	lr, ok := svc.RedisLocker.Lock(types.BuildLockKeyTask(t.Id))
	if !ok {
		logger.Errorw("have another goroutine do it", logx.Field("task", t))
		return nil, errors.New("have another goroutine do it")
	}
	return &tasker{
		Logger:         logger,
		ctx:            ctx,
		svc:            svc,
		t:              t,
		workId:         workId,
		LockerResource: lr,
	}, nil
}

func (t *tasker) Dispatch() error {
	defer t.Unlock()

	app, err := httpc.NewApp(t.t.Name, t.t.CallbackUrl)
	if err != nil {
		return err
	}

	if err := t.verify(); err != nil {
		return err
	}

	req := types.CallbackReq{
		TaskId:          int(t.t.Id),
		TaskName:        t.t.Name,
		TaskType:        t.t.Type,
		Msg:             t.t.Msg,
		NextTriggerTime: t.t.TriggerTime,
	}
	reply := types.CallbackReply{}
	_, reqErr := app.Client().WithData(req).PostCtx(t.ctx, "", &reply)

	curT := uint64(time.Now().Unix())

	t.t.TriggerNum += 1
	t.t.UpdatedAt = curT

	if reply.Code == 0 {
		t.t.Status = 4 // 已执行
		t.t.DeletedAt = curT
	} else {
		if t.t.TriggerType == 1 || (t.t.TriggerNum >= DefaultMaxTriggerNum) {
			t.t.Status = 5 // 失败
			t.t.DeletedAt = curT
		} else {
			t.t.NextTriggerTime = t.getNextTriggerTime(t.t.NextTriggerTime, t.t.TriggerNum-1)
		}
	}

	logx.Infow("dispatcher", logx.Field("t", *t.t), logx.Field("workId", t.workId), logx.Field("reply", reply))

	if err := t.svc.TaskModelW.Update(t.ctx, t.t); err != nil {
		return err
	}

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

	sLog := model.SchedulerLog{
		TaskId:     t.t.Id,
		TriggerNum: t.t.TriggerNum + 1,
		ReplyCode:  uint64(replyCode),
		ReplyMsg:   replyMsg,
		ReplyData:  replyData,
		UpdatedAt:  curT,
		CreatedAt:  curT,
		DeletedAt:  0,
	}

	if _, err := t.svc.SchedulerLogModelW.Insert(t.ctx, &sLog); err != nil {
		return err
	}

	return nil
}

func (t *tasker) getNextTriggerTime(curT uint64, num uint64) uint64 {
	if num == 0 {
		return uint64(time.Now().Add(time.Minute).Unix())
	}
	if num == 1 {
		return uint64(time.Now().Add(time.Minute * 5).Unix())
	}
	if num == 2 {
		return uint64(time.Now().Add(time.Minute * 10).Unix())
	}

	return curT
}

func (t *tasker) verify() error {
	if t.t.TriggerType != types.TriggerTypeMulti && t.t.TriggerType != types.TriggerTypeOnlyOnce {
		return errors.New("trigger type is invalid")
	}
	if (t.t.TriggerType == types.TriggerTypeMulti && t.t.TriggerNum >= DefaultMaxTriggerNum) ||
		(t.t.TriggerType == types.TriggerTypeOnlyOnce && t.t.TriggerNum == 1) {
		return errors.New("trigger exceeds the maximum limit")
	}

	return nil
}
