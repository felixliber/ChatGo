package util

import (
	"log"

	"github.com/bwmarrin/snowflake"
)

var node *snowflake.Node

func InitSnowflake() {
	var err error
	node, err = snowflake.NewNode(1)
	if err != nil {
		log.Fatalf("初始化雪花算法失败: %v", err)
	}
}

// GenerateID 生成全局唯一ID
func GenerateID() int64 {
	return node.Generate().Int64()
}
