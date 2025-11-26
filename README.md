# x-scheduler
公司调度服务

接口约定

请求参数
{
    "taskId": 1000,   // 任务ID
    "taskName": "name", // 任务名
    "msg": "{}"  // 业务自定义消息，比如传递订单ID  {"id": 100}
}

业务端返回
{
    "code": 1000,  // 0表示成功
    "msg": 'ok',  
    "data": {},  // 对象 
}