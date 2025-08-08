package worker

import "sync"

var taskChan = make(chan func(), 100)
var once sync.Once

func initWorkerPool() {
	for i := 0; i < 5; i++ {
		go func() {
			for task := range taskChan {
				task()
			}
		}()
	}
}

func SubmitTask(task func()) {
	once.Do(initWorkerPool)
	taskChan <- task
}
