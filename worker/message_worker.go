package worker

import (
	"ChatGo/dao"
	"ChatGo/model"
	"context"
	"encoding/json"
	"log"
	"time"
)

const (
	batchSize    = 100
	flushTimeout = 500 * time.Millisecond
)

// MessageWorker 异步消息落库worker
type MessageWorker struct {
	redisDAO *dao.RedisDAO
	msgDAO   *dao.MessageDAO
}

// NewMessageWorker 构造函数
func NewMessageWorker(redisDAO *dao.RedisDAO, msgDAO *dao.MessageDAO) *MessageWorker {
	return &MessageWorker{redisDAO: redisDAO, msgDAO: msgDAO}
}

// Start 启动worker，阻塞运行，在main.go中用go启动
func (w *MessageWorker) Start() {
	log.Println("MessageWorker 启动")
	buffer := make([]model.Message, 0, batchSize)
	timer := time.NewTimer(flushTimeout)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			// 超时触发，不管buffer有多少条都flush
			if len(buffer) > 0 {
				w.flush(buffer)
				buffer = buffer[:0]
			}
			timer.Reset(flushTimeout)

		default:
			// 尝试从Redis取一条消息，最多等flushTimeout
			ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
			data, err := w.redisDAO.PopMessage(ctx)
			cancel()

			if err != nil {
				// 超时或其他错误，继续循环
				continue
			}

			var msg model.Message
			if err := json.Unmarshal(data, &msg); err != nil {
				log.Printf("消息反序列化失败: %v", err)
				continue
			}

			buffer = append(buffer, msg)

			if len(buffer) >= batchSize {
				w.flush(buffer)
				buffer = buffer[:0]
				timer.Reset(flushTimeout)
			}
		}
	}
}

// flush 批量写入MySQL
func (w *MessageWorker) flush(msgs []model.Message) {
	if err := w.msgDAO.BatchCreate(msgs); err != nil {
		log.Printf("批量写入失败: %v", err)
	} else {
		log.Printf("批量写入 %d 条消息", len(msgs))
	}
}
