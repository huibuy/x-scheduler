package types

import "fmt"

const (
	// 任务维度的锁
	LockKeyTask = "X-SCHEDULER:LOCKER:TASK:%d"

	// 是否已经有任务在调度了
	LockIsExistsSchedRunning = "X-SCHEDULER:IS-EXISTS:SCHED:RUNNING"
)

func BuildLockKeyTask(taskId uint64) string {
	return fmt.Sprintf(LockKeyTask, taskId)
}

const (
	TriggerTypeOnlyOnce = 1
	TriggerTypeMulti    = 2
)
