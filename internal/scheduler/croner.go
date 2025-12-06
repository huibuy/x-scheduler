package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"x-scheduler/internal/model"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/tools"
	"x-scheduler/internal/types"

	"github.com/gorhill/cronexpr"
	"github.com/bestsolana/go-kit/core/logx"
	"github.com/bestsolana/go-kit/core/stores/redis"
	"github.com/bestsolana/go-kit/rest/httpc"
)

type Croner interface {
	Dispatch() error
}

type croner struct {
	logx.Logger
	redis.LockerResource

	t      *model.Task
	ctx    context.Context
	svc    *svc.ServiceContext
	workId int
}

func NewCroner(ctx context.Context, svc *svc.ServiceContext, t *model.Task, workId int) (Croner, error) {
	logger := logx.WithContext(ctx)
	lr, ok := svc.RedisLocker.Lock(types.BuildLockKeyTask(t.Id))
	if !ok {
		logger.Errorw("have another goroutine do it", logx.Field("task", t))
		return nil, errors.New("have another goroutine do it")
	}
	return &croner{
		Logger:         logger,
		ctx:            ctx,
		svc:            svc,
		t:              t,
		workId:         workId,
		LockerResource: lr,
	}, nil
}

func (t *croner) Dispatch() error {
	defer t.Unlock()

	app, err := httpc.NewApp(t.t.Name, t.t.CallbackUrl)
	if err != nil {
		return err
	}

	if err := t.verify(); err != nil {
		return err
	}

	curT := uint64(time.Now().Unix())
	expression, err := cronexpr.Parse(t.t.CronExpr)
	if err != nil {
		return err
	}

	t1, err := tools.FormatToDestLocationFromTime(time.Now(), "Asia/Shanghai")
	if err != nil {
		return err
	}

	tTime := expression.Next(t1)

	nextTriggerTime := uint64(tTime.Unix())

	//nextTriggerTime := t.getNextTriggerTime(t.t.NextTriggerTime, t.t.TriggerNum)
	//if nextTriggerTime+300 >= uint64(t2.Unix()) {
	//	nextTriggerTime = uint64(t2.Unix())
	//}

	req := types.CallbackReq{
		TaskId:          int(t.t.Id),
		TaskName:        t.t.Name,
		TaskType:        t.t.Type,
		Msg:             t.t.Msg,
		NextTriggerTime: nextTriggerTime,
	}
	reply := types.CallbackReply{}
	_, reqErr := app.Client().WithData(req).PostCtx(t.ctx, "", &reply)

	t.t.TriggerNum += 1
	t.t.UpdatedAt = curT
	t.t.NextTriggerTime = nextTriggerTime
	if reply.Code == 0 {
		t.t.Status = 1 // 再次回到待触发
		t.t.TriggerNum = 0
		t.t.UpdatedAt = curT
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

func (t *croner) getNextTriggerTime(curT uint64, num uint64) uint64 {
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

func (t *croner) verify() error {
	if t.t.TriggerType != types.TriggerTypeMulti && t.t.TriggerType != types.TriggerTypeOnlyOnce {
		return errors.New("trigger type is invalid")
	}
	if (t.t.TriggerType == types.TriggerTypeMulti && t.t.TriggerNum >= DefaultMaxTriggerNum) ||
		(t.t.TriggerType == types.TriggerTypeOnlyOnce && t.t.TriggerNum == 1) {
		return errors.New("trigger exceeds the maximum limit")
	}

	return nil
}
