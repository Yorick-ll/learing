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

7. go执行顺序问题
    1. 普通代码，同一个goroutine 顺序执行
    2. 多个goroutine 值要用了Go关键字，执行顺序由调度器决定，执行顺序不一样

    如何保证顺序
      a. 用channel做信号,保证A先做完再到B
      done := make(chan struct{})

      go func(){
        close(done) 通知A完成
      }()
      <- done 等A完成
        // B

        b. 用waitgrloup 等全部完成 不保证谁先，只保证都结束

        var wg sync.WaitGroup
        wg.Add(2)

        go func(){defer wg.Done() }()
        go func(){defer wg.Done() }()

        wg.Wait()

8. waitgroup
    让协程等待一组协程都执行完再继续往下走
    defer 把代码延迟执行，等当前函数快要返回时在执行
    
