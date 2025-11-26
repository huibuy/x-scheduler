package types

type CallbackReq struct {
	TaskId          int    `json:"taskId"`
	TaskName        string `json:"taskName"`
	TaskType        string `json:"taskType"` // 任务类型 cron / once
	NextTriggerTime uint64 `json:"nextTriggerTime"`
	Msg             string `json:"msg"`
}

type CallbackReply struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}
