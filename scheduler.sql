create database scheduler;

create table Task (
  id int unsigned auto_increment,
  name varchar(512) default '' comment '任务名',
  type varchar(18) default '' comment '任务类型 cron-周期任务 once-一次性任务',
  cronExpr varchar(256) default '' comment 'cron表达式',
  level tinyint unsigned default 0 comment '任务等级 1-高 2-中 3-低 等级越高能得到更多的调度机会',
  priority int unsigned default 1 comment '优先级 默认1 数字越大优先级越高',
  triggerType tinyint unsigned default 0 comment '触发类型 1-只能触发一次 2-允许触发多次',
  triggerTime int unsigned default 0 comment '初始触发时间',
  nextTriggerTime int unsigned default 0 comment '下次触发时间',
  status tinyint default 0 comment '状态 0-unkown 1-待触发 2-已暂停 3-已取消 4-已完成',
  msg varchar(1024) default '' comment '业务携带的消息',
  triggerNum int unsigned default 0 comment '触发次数',
  callbackMethod varchar(16) default 'POST' comment '回调请求方式',
  callbackUrl varchar(1024) default '' comment '回调地址',
  updatedAt int unsigned default 0,
  createdAt int unsigned default 0,
  deletedAt int unsigned default 0,
  primary key(id),
  index idx_type(type),
  index idx_status(status),
  index idx_nextTriggerTime(nextTriggerTime),
  index idx_deletedAt(deletedAt)
) engine=innodb default charset=utf8mb4 comment '任务表';

create table SchedulerLog (
  id int unsigned auto_increment,
  taskId int unsigned default 0 comment '任务ID',
  triggerNum int unsigned default 0 comment '触发次数',
  replyCode int unsigned default 0 comment '业务方返回Code',
  replyMsg varchar(256) default '' comment '业务方返回Msg',
  replyData varchar(5000) default '' comment '业务方返回data',
  updatedAt int unsigned default 0,
  createdAt int unsigned default 0,
  deletedAt int unsigned default 0,
  primary key(id),
  index idx_taskId(taskId),
  index idx_deletedAt(deletedAt)
) engine=innodb default charset=utf8mb4 comment '任务表';


alter table Task add column triggerTime int unsigned default 0 comment '初始触发时间' after triggerType;