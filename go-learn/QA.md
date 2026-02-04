1. 什么是channel
管道，用于协程间的通信，数据结构是一个环形数组
暂停和恢复
    暂停 调用go park方法，状态改成waiting sender list 存储waiting 
恢复 调度器里面 go ready，pop 
生产和消费速度不一样会造成阻塞
gmp 并发模型
    g协程
    m线程
2. 如何声明一个channel
变量 := make(chan 类型, number)

3.如何往channel中写入数据或读取数据
写入 chan <- 变量
读取 变量 >- chan


4. channel的类型有哪些
无缓冲 make(chan int)
有缓冲 make(chan init , number) number是缓冲数量


5. goroutine和线程的关系
Goroutine的执行依赖线程
协程和线程是多对一的关系

6. 如何声明一个goroutine
go func(){}()
go 关键字 + 函数
