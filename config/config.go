package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

var DB *gorm.DB
var RDB *redis.Client

func Init() {
	initViper()
	initDB()
	initRedis()
}

func initViper() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}
}

func initDB() {
	cfg := DBConfig{
		Host:     viper.GetString("database.host"),
		Port:     viper.GetInt("database.port"),
		User:     viper.GetString("database.user"),
		Password: viper.GetString("database.password"),
		DBName:   viper.GetString("database.dbname"),
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 设置连接池配置
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取底层DB失败: %v", err)
	}
	sqlDB.SetMaxOpenConns(50)                 // 最多50个MySQL连接
	sqlDB.SetMaxIdleConns(10)                 // 空闲连接池保留10个
	sqlDB.SetConnMaxLifetime(time.Minute * 5) // 连接最长存活5分钟

	DB = db
	log.Println("数据库连接成功")
}

func initRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", viper.GetString("redis.host"), viper.GetInt("redis.port")),
		Password: viper.GetString("redis.password"),
		DB:       viper.GetInt("redis.db"),
	})

	if err := RDB.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("连接Redis失败: %v", err)
	}

	log.Println("Redis连接成功")
}
